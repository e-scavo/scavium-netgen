package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2187: a handoff performed through an independent SQLite handle while
// receipt RPC is blocked must not be inherited by a live-token batch. This
// exercises the generation pin with a real persisted successor lease.
func TestFencedBatch2187LiveTokenRejectsRPCSuccessor(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	ctx := context.Background()
	var path, hash string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	initial, err := first.AcquireReconciliationFence(ctx, "first-2187", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &takeoverReceipt1139{reconciliationRPC86: base, entered: make(chan struct{}, 1), release: make(chan struct{})}
	current := make(chan ReconciliationFence, 1)
	current <- *initial
	done := make(chan error, 1)
	go func() {
		_, e := first.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, func() ReconciliationFence { v := <-current; current <- v; return v }, 1)
		done <- e
	}()
	select {
	case <-rpc.entered:
	case <-time.After(5 * time.Second):
		close(rpc.release)
		t.Fatal("RPC not entered")
	}
	if err := second.ReleaseReconciliationFence(ctx, *initial); err != nil {
		close(rpc.release)
		t.Fatal(err)
	}
	successor, err := second.AcquireReconciliationFence(ctx, "successor-2187", time.Minute)
	if err != nil {
		close(rpc.release)
		t.Fatal(err)
	}
	// The provider now advertises a valid successor; the pass must remain
	// pinned to the original identity and refuse this handoff.
	<-current
	current <- *successor
	close(rpc.release)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("recovery accepted successor authority")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("recovery stalled")
	}
	if base.sends != 0 {
		t.Fatal("recovery broadcasted")
	}
	assertPendingWithoutProof320(t, first, id)
}
