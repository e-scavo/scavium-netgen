package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter4012: a failed audit insert must not publish either kind of privileged
// catalog creation; after the fault is removed the same identifier must work.
func TestAdmin4012CreateAuditFailureRollbackAndRecovery(t *testing.T) {
	for _, tc := range []struct {
		name, action, table, id string
		create                  func(*Store, context.Context) error
	}{
		{"campaign", "campaign_create", "campaigns", "campaign4012", func(s *Store, ctx context.Context) error {
			_, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign4012", Name: "Campaign", Scope: domain.CampaignScopePublic}, "operator")
			return err
		}},
		{"token", "token_create", "faucet_tokens", "token4012", func(s *Store, ctx context.Context) error {
			_, err := s.CreateFaucetTokenWithAudit(ctx, domain.FaucetTokenCatalogEntry{ID: "token4012", Symbol: "TST", Name: "Test", Type: "native", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(10)}, "operator")
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_create_4012 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='`+tc.action+`' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
				t.Fatal(err)
			}
			if err := tc.create(s, ctx); err == nil {
				t.Fatal("creation succeeded despite rejected audit")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tc.table+` WHERE id=?`, tc.id).Scan(&count); err != nil || count != 0 {
				t.Fatalf("mutation persisted count=%d err=%v", count, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_create_4012`); err != nil {
				t.Fatal(err)
			}
			if err := tc.create(s, ctx); err != nil {
				t.Fatalf("recovery failed: %v", err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tc.table+` WHERE id=?`, tc.id).Scan(&count); err != nil || count != 1 {
				t.Fatalf("recovery mutation count=%d err=%v", count, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action=? AND target=?`, tc.action, tc.id).Scan(&count); err != nil || count != 1 {
				t.Fatalf("recovery audit count=%d err=%v", count, err)
			}
		})
	}
}
