package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
	"time"
)

// A one-shot operator does not renew its lease. A successor taking over while
// its receipt RPC is blocked must not allow the old operator to confirm.
func TestFence1141OneShotExpiryDuringRPCRejectsOldOwner(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	var path, hash string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &takeoverReceipt1139{reconciliationRPC86: base, entered: make(chan struct{}, 1), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		_, e := first.ReconcileConfirmedSignedTransactionsOnce345(context.Background(), rpc, 3, "oneshot-1141", 350*time.Millisecond, 1)
		done <- e
	}()
	select {
	case <-rpc.entered:
	case <-time.After(8 * time.Second):
		close(rpc.release)
		t.Fatal("RPC not entered")
	}
	time.Sleep(450 * time.Millisecond)
	successor, err := second.AcquireReconciliationFence(context.Background(), "successor-1141", 3*time.Second)
	if err != nil {
		close(rpc.release)
		t.Fatal(err)
	}
	close(rpc.release)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expired one-shot operator committed")
		}
	case <-time.After(8 * time.Second):
		t.Fatal("operator did not finish")
	}
	assertPendingWithoutProof320(t, second, id)
	summary, err := second.ReconcileConfirmedSignedTransactionsFenced(context.Background(), base, 3, *successor, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("successor recovery %+v: %v", summary, err)
	}
	if err := second.ReleaseReconciliationFence(context.Background(), *successor); err != nil {
		t.Fatal(err)
	}
	if base.sends != 0 {
		t.Fatal("unexpected payment broadcast")
	}
}
