package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// A final inspection can finish at the same instant the operator context is
// cancelled. Neither the inspection result nor the successful SQLite writes
// permit reporting a successful recovery after that cancellation.
func TestRecoveryOperator1423FinalInspectionCancellationFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	inspected := false
	_, err := s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, rpc, 3, "final-cancel-1423", time.Second, 1, func(context.Context) error {
		inspected = true
		cancel()
		return nil
	})
	if !inspected {
		t.Fatal("final inspection was not reached")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled recovery acknowledged success: %v", err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-final-cancel-1423", time.Second)
	if err != nil {
		t.Fatalf("lease not released: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
