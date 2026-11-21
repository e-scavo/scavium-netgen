package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter1411: the status change and its audit must share the same timestamp,
// and an audit insertion failure must roll back the status change entirely.
func TestAdminClaimAudit1411AtomicTimestampAndRollback(t *testing.T) {
	for _, tc := range []struct {
		name    string
		initial domain.ClaimStatus
		action  string
		run     func(*Store, context.Context, string) (bool, error)
	}{
		{"retry", domain.ClaimStatusFailed, "retry_claim", func(s *Store, ctx context.Context, id string) (bool, error) {
			return s.AdminRetryClaimWithAudit(ctx, id, "operator")
		}},
		{"cancel", domain.ClaimStatusQueued, "cancel_claim", func(s *Store, ctx context.Context, id string) (bool, error) {
			return s.AdminCancelClaimWithAudit(ctx, id, "operator")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "claim-1411-" + tc.name
			c := testClaim(id)
			c.Status = tc.initial
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_audit_1411 BEFORE INSERT ON admin_audit_logs BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
				t.Fatal(err)
			}
			changed, err := tc.run(s, ctx, id)
			if changed || err == nil {
				t.Fatalf("audit failure did not abort: changed=%v err=%v", changed, err)
			}
			got, err := s.GetClaim(ctx, id)
			if err != nil || got.Status != tc.initial {
				t.Fatalf("status changed despite rollback: %+v %v", got, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_audit_1411`); err != nil {
				t.Fatal(err)
			}
			changed, err = tc.run(s, ctx, id)
			if err != nil || !changed {
				t.Fatalf("transition failed: %v %v", changed, err)
			}
			var updated, audited string
			err = s.db.QueryRowContext(ctx, `SELECT r.updated_at,a.created_at FROM requests r JOIN admin_audit_logs a ON a.target=r.id AND a.action=? WHERE r.id=?`, tc.action, id).Scan(&updated, &audited)
			if err != nil || updated != audited {
				t.Fatalf("timestamp divergence: %q %q %v", updated, audited, err)
			}
			changed, err = tc.run(s, ctx, id)
			if err != nil || changed {
				t.Fatalf("duplicate transition: %v %v", changed, err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action=?`, id, tc.action).Scan(&n); err != nil || n != 1 {
				t.Fatalf("duplicate audit: %d %v", n, err)
			}
		})
	}
}
