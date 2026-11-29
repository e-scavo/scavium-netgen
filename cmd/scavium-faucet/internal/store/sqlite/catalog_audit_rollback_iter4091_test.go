package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A failed durable audit must never expose an unaudited catalog mutation.
// After removing the fault, the exact same request must be safe to retry.
func TestCatalog4091AuditFailureRollbackAndRetry(t *testing.T) {
	for _, action := range []string{"campaign_create", "campaign_update", "token_create", "token_update"} {
		t.Run(action, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			campaign := domain.Campaign{ID: "audit-campaign-4091", Name: "before", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(100), CreatedAt: now, UpdatedAt: now}
			token := domain.FaucetTokenCatalogEntry{ID: "audit-token-4091", Symbol: "T91", Name: "before", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), CreatedAt: now, UpdatedAt: now}
			if action == "campaign_update" {
				var err error
				campaign, err = s.CreateCampaign(ctx, campaign)
				if err != nil {
					t.Fatal(err)
				}
				campaign.Name = "after"
			}
			if action == "token_update" {
				var err error
				token, err = s.CreateFaucetToken(ctx, token)
				if err != nil {
					t.Fatal(err)
				}
				token.Name = "after"
			}
			_, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_catalog_audit_4091 BEFORE INSERT ON admin_audit_logs WHEN NEW.action = '`+action+`' BEGIN SELECT RAISE(ABORT, 'audit rejected'); END`)
			if err != nil {
				t.Fatal(err)
			}
			attempt := func() error {
				switch action {
				case "campaign_create":
					_, e := s.CreateCampaignWithAudit(ctx, campaign, "operator")
					return e
				case "campaign_update":
					_, e := s.UpdateCampaignWithAudit(ctx, campaign, "operator")
					return e
				case "token_create":
					_, e := s.CreateFaucetTokenWithAudit(ctx, token, "operator")
					return e
				default:
					_, e := s.UpdateFaucetTokenWithAudit(ctx, token, "operator")
					return e
				}
			}
			if err = attempt(); err == nil {
				t.Fatal("audit failure allowed catalog mutation")
			}
			if action == "campaign_create" {
				_, err = s.GetCampaign(ctx, campaign.ID)
				if !errors.Is(err, ErrNotFound) {
					t.Fatalf("campaign created: %v", err)
				}
			}
			if action == "token_create" {
				_, err = s.GetFaucetToken(ctx, token.ID)
				if !errors.Is(err, ErrNotFound) {
					t.Fatalf("token created: %v", err)
				}
			}
			if action == "campaign_update" {
				got, e := s.GetCampaign(ctx, campaign.ID)
				if e != nil || got.Name != "before" {
					t.Fatalf("campaign updated: %+v %v", got, e)
				}
			}
			if action == "token_update" {
				got, e := s.GetFaucetToken(ctx, token.ID)
				if e != nil || got.Name != "before" {
					t.Fatalf("token updated: %+v %v", got, e)
				}
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER reject_catalog_audit_4091`); err != nil {
				t.Fatal(err)
			}
			if err = attempt(); err != nil {
				t.Fatalf("retry after audit recovery: %v", err)
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action=?`, action).Scan(&count); err != nil || count != 1 {
				t.Fatalf("audit count=%d err=%v", count, err)
			}
		})
	}
}
