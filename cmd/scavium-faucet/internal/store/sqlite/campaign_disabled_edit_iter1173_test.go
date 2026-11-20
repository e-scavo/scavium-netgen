package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Editing a disabled ERC20 campaign is allowed, but editing must never become
// an implicit activation or create a successful activation audit.
func TestCampaign1173DisabledERC20EditsRemainDisabled(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('erc1173','E','Example','erc20','0x2222222222222222222222222222222222222222',18,'1','1',1,'','','0x1111111111111111111111111111111111111111',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign1173", Name: "Before", TokenID: "erc1173", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.Name = "After"
	c.UpdatedAt = now.Add(time.Second)
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled || got.Name != "After" {
		t.Fatalf("disabled edit failed: %+v %v", got, err)
	}
	c.Enabled = true
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("disabled edit permitted later enable")
	}
	got, err = s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled || got.Name != "After" {
		t.Fatalf("rejected activation modified campaign: %+v %v", got, err)
	}
	var updates int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&updates); err != nil {
		t.Fatal(err)
	}
	if updates != 1 {
		t.Fatalf("expected one successful edit audit, got %d", updates)
	}
}
