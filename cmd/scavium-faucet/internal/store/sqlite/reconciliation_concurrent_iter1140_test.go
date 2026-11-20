package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"testing"
	"time"
)

// A broken RPC may ignore cancellation. The lease must still be released by
// the operator, and a later owner must be able to resume without broadcast.
type ignoringCancellationReceipt1140 struct {
	*reconciliationRPC86
	entered chan struct{}
	release chan struct{}
}

func (c *ignoringCancellationReceipt1140) TransactionReceipt(_ context.Context, _ common.Hash) (*types.Receipt, error) {
	select {
	case c.entered <- struct{}{}:
	default:
	}
	<-c.release
	return nil, ethereum.NotFound
}
func TestFence1140UncooperativeRPCCancellationReleasesLease(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &ignoringCancellationReceipt1140{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 110}, entered: make(chan struct{}, 1), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		_, e := first.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "uncooperative-1140", 3*time.Second, 1)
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
			t.Fatalf("cancellation lost: %v", err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("operator blocked")
	}
	assertPendingWithoutProof320(t, second, id)
	token, err := second.AcquireReconciliationFence(context.Background(), "successor-1140", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected payment broadcast")
	}
}
