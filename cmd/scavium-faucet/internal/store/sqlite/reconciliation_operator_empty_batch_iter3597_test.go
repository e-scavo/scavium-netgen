package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter3597: empty durable inventory is still an operator transaction. Both
// public modes must release the exact fence and permit a subsequent operator
// to acquire it; a successful empty batch must not leave a phantom lease.
func TestRecovery3597EmptyOperatorPassReleasesLease(t *testing.T) {
	for _, mode := range []string{"once", "renewing"} {
		t.Run(mode, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
			var err error
			if mode == "once" {
				_, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "empty-3597", time.Second, 1)
			} else {
				_, err = s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "empty-3597", time.Second, 1)
			}
			if err != nil {
				t.Fatalf("empty %s recovery: %v", mode, err)
			}
			token, err := s.AcquireReconciliationFence(ctx, "successor-3597", time.Second)
			if err != nil {
				t.Fatalf("lease leaked after %s: %v", mode, err)
			}
			if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Iter3598: cancelled operator calls must not consume a durable lease or
// silently become successful empty passes. Check both operator modes.
func TestRecovery3598CancelledOperatorNeverAcquiresLease(t *testing.T) {
	for _, mode := range []string{"once", "renewing"} {
		t.Run(mode, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
			var err error
			if mode == "once" {
				_, err = s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "cancelled-3598", time.Second, 1)
			} else {
				_, err = s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "cancelled-3598", time.Second, 1)
			}
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("%s cancellation: %v", mode, err)
			}
			token, err := s.AcquireReconciliationFence(context.Background(), "successor-3598", time.Second)
			if err != nil {
				t.Fatalf("cancelled %s retained lease: %v", mode, err)
			}
			if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
				t.Fatal(err)
			}
		})
	}
}
