package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// A historical transaction is a durable payout signal even when the signed
// journal is absent. Admin retry/cancel must not discard or requeue it.
func TestAdminTransactionHistory1795BlocksAllTransitions(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status domain.ClaimStatus
		run    func(*Store, context.Context, string) (bool, error)
	}{
		{"retry-direct", domain.ClaimStatusFailed, func(s *Store, c context.Context, id string) (bool, error) { return s.AdminRetryClaim(c, id) }},
		{"cancel-direct", domain.ClaimStatusQueued, func(s *Store, c context.Context, id string) (bool, error) { return s.AdminCancelClaim(c, id, "") }},
		{"retry-audited", domain.ClaimStatusFailed, func(s *Store, c context.Context, id string) (bool, error) {
			return s.AdminRetryClaimWithAudit(c, id, "operator")
		}},
		{"cancel-audited", domain.ClaimStatusQueued, func(s *Store, c context.Context, id string) (bool, error) {
			return s.AdminCancelClaimWithAudit(c, id, "operator")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "admin-history-1795-" + tc.name
			c := testClaim(id)
			c.Status = tc.status
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, id, "0x"+id, "0xsender", "0xrecipient", "1", "pending", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"); err != nil {
				t.Fatal(err)
			}
			changed, err := tc.run(s, ctx, id)
			if err != nil || changed {
				t.Fatalf("unsafe admin transition: changed=%v err=%v", changed, err)
			}
			got, err := s.GetClaim(ctx, id)
			if err != nil || got.Status != tc.status {
				t.Fatalf("claim mutated: status=%s err=%v", got.Status, err)
			}
		})
	}
}
