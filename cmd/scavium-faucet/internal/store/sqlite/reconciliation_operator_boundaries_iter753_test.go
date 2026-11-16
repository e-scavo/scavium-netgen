package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Operator-facing recovery entrypoints must fail closed without panicking or
// creating leases when the caller supplies a missing context or store.
func TestRecoveryOperatorBoundaries753(t *testing.T) {
	var missing *Store
	valid := openTempStore(t)
	defer valid.Close()
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"fenced-nil-context", func() error {
			_, err := valid.ReconcileConfirmedSignedTransactionsFenced(nil, nil, 1, ReconciliationFence{}, 1)
			return err
		}},
		{"once-nil-context", func() error {
			_, err := valid.ReconcileConfirmedSignedTransactionsOnce345(nil, nil, 1, "owner", time.Second, 1)
			return err
		}},
		{"once-nil-store", func() error {
			_, err := missing.ReconcileConfirmedSignedTransactionsOnce345(context.Background(), nil, 1, "owner", time.Second, 1)
			return err
		}},
		{"once-uninitialized-store", func() error {
			_, err := (&Store{}).ReconcileConfirmedSignedTransactionsOnce345(context.Background(), nil, 1, "owner", time.Second, 1)
			return err
		}},
		{"simple-nil-store", func() error {
			_, err := missing.ReconcileConfirmedSignedTransactions(context.Background(), nil, 1)
			return err
		}},
		{"simple-uninitialized-store", func() error {
			_, err := (&Store{}).ReconcileConfirmedSignedTransactions(context.Background(), nil, 1)
			return err
		}},
		{"fenced-nil-store", func() error {
			_, err := missing.ReconcileConfirmedSignedTransactionsFenced(context.Background(), nil, 1, ReconciliationFence{}, 1)
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); err == nil {
				t.Fatal("expected fail-closed operator error")
			} else if errors.Is(err, context.Canceled) {
				t.Fatalf("unexpected cancellation: %v", err)
			}
		})
	}
}
