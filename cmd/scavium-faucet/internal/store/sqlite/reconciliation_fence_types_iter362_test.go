package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter362: SQLite affinity must not silently coerce corrupt fence values into
// authorization to reserve payouts or to acquire a new operator lease.
func TestFencePhysicalTypesFailClosed362(t *testing.T) {
	cases := []struct{ name, update string }{
		{"generation-real", `UPDATE reconciliation_fence SET generation=1.5 WHERE id=1`},
		{"generation-blob", `UPDATE reconciliation_fence SET generation=x'31' WHERE id=1`},
		{"owner-blob", `UPDATE reconciliation_fence SET owner=x'616263' WHERE id=1`},
		{"expiry-blob", `UPDATE reconciliation_fence SET expires_at=x'313937302d30312d30315430303a30303a30305a' WHERE id=1`},
		{"unowned-future", `UPDATE reconciliation_fence SET owner='',expires_at='2999-01-01T00:00:00Z' WHERE id=1`},
		{"owner-whitespace", `UPDATE reconciliation_fence SET owner=' operator ',expires_at='2999-01-01T00:00:00Z' WHERE id=1`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, tc.update); err != nil {
				t.Fatal(err)
			}
			if _, err := s.AcquireReconciliationFence(ctx, "operator-362", time.Minute); err == nil {
				t.Fatal("corrupt fence permitted acquisition")
			}
			if _, err := s.DequeueOneForPayout(ctx); err == nil {
				t.Fatal("corrupt fence permitted exclusive payout reservation")
			}
			if _, err := s.DequeueBatch(ctx, 1); err == nil {
				t.Fatal("corrupt fence permitted legacy payout reservation")
			}
		})
	}
}

// Iter363: after a valid release, both payout reservation paths must no longer
// be blocked by the operator lease (they may still reject for other reasons).
func TestFenceReleasedAllowsReservationGate363(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "operator-363", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		t.Fatalf("released fence still blocks reservation: %v", err)
	}
}
