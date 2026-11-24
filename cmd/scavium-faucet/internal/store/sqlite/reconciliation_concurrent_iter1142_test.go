package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type ignoredCancelConfirmed1142 struct {
	*reconciliationRPC86
	entered chan struct{}
	release chan struct{}
}

func (c *ignoredCancelConfirmed1142) TransactionReceipt(_ context.Context, hash common.Hash) (*types.Receipt, error) {
	select {
	case c.entered <- struct{}{}:
	default:
	}
	<-c.release
	return c.reconciliationRPC86.TransactionReceipt(context.Background(), hash)
}
func TestFence1142CancelledSuccessfulRPCNeverConfirms(t *testing.T) {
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
	rpc := &ignoredCancelConfirmed1142{reconciliationRPC86: base, entered: make(chan struct{}, 1), release: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, e := first.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "cancelled-success-1142", 3*time.Second, 1)
		done <- e
	}()
	select {
	case <-rpc.entered:
	case <-time.After(8 * time.Second):
		close(rpc.release)
		t.Fatal("RPC not entered")
	}
	cancel()
	close(rpc.release)
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation: %v", err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("operator did not finish")
	}
	assertPendingWithoutProof320(t, second, id)
	token, err := second.AcquireReconciliationFence(context.Background(), "successor-1142", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := second.ReconcileConfirmedSignedTransactionsFenced(context.Background(), base, 3, *token, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("successor recovery %+v: %v", summary, err)
	}
	if err := second.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	if base.sends != 0 {
		t.Fatal("unexpected payment broadcast")
	}
}
