package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter2328-2330: a canonical receipt is not sufficient if the durable
// reconciliation authority changes between independent RPC inspections.
// The mutation is made through a second SQLite connection, not the store
// executing reconciliation. No broadcast or payout transition is permitted.
func TestRecovery2328To2330AuthorityChangesDuringSecondInspection(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(context.Context, *Store, ReconciliationFence) error
	}{
		{"2328-successor-takeover", func(ctx context.Context, other *Store, old ReconciliationFence) error {
			if _, err := other.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
				return err
			}
			_, err := other.AcquireReconciliationFence(ctx, "successor-2328", time.Minute)
			return err
		}},
		{"2329-authority-release", func(ctx context.Context, other *Store, old ReconciliationFence) error {
			return other.ReleaseReconciliationFence(ctx, old)
		}},
		{"2330-authority-corruption", func(ctx context.Context, other *Store, old ReconciliationFence) error {
			_, err := other.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner=? WHERE id=1`, "tampered-2330")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			var path string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			other, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			fence, err := s.AcquireReconciliationFence(ctx, "original-2328", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			base, err := recovery815RPC(s, claim)
			if err != nil {
				t.Fatal(err)
			}
			var mutationErr error
			rpc := &driftingRPC2323{reconciliationRPC86: base}
			rpc.change = func(_ *driftingRPC2323) { mutationErr = tc.mutate(ctx, other, *fence) }
			err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence)
			if mutationErr != nil {
				t.Fatalf("authority mutation: %v", mutationErr)
			}
			if rpc.receipts < 2 {
				t.Fatalf("second inspection not reached: %d", rpc.receipts)
			}
			if err == nil {
				t.Fatal("stale or corrupt authority authorized confirmation")
			}
			assertPendingWithoutProof320(t, s, claim)
			if rpc.sends != 0 {
				t.Fatalf("unexpected broadcast: %d", rpc.sends)
			}
			if tc.name == "2330-authority-corruption" {
				if _, err := other.AcquireReconciliationFence(ctx, "new-2330", time.Minute); err == nil {
					t.Fatal("corrupt authority accepted")
				}
				return
			}
			if tc.name == "2329-authority-release" {
				successor, err := other.AcquireReconciliationFence(ctx, "successor-2329", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
				fence = successor
			} else {
				// Reconstruct the canonical successor token from the durable row.
				var raw string
				if err := other.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&fence.Generation, &fence.Owner, &raw); err != nil {
					t.Fatal(err)
				}
				fence.ExpiresAt, err = time.Parse(time.RFC3339Nano, raw)
				if err != nil {
					t.Fatal(err)
				}
			}
			good, err := recovery815RPC(s, claim)
			if err != nil {
				t.Fatal(err)
			}
			if err := other.InspectRecordAndResolveConfirmedFenced(ctx, good, claim, 3, *fence); err != nil {
				t.Fatalf("successor recovery: %v", err)
			}
			if good.sends != 0 {
				t.Fatal("successor retransmitted payout")
			}
			assertSingleConfirmation1076(t, other, claim)
		})
	}
}
