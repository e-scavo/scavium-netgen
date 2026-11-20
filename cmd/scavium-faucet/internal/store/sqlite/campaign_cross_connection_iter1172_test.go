package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A separate administrator connection cannot bypass the ERC20 activation gate
// after the catalog entry and campaign were written by another connection.
func TestCampaign1172IndependentConnectionRejectsUnverifiedActivation(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	_, err = first.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('erc1172','E','Example','erc20','0x2222222222222222222222222222222222222222',18,'1','1',1,'','','0x1111111111111111111111111111111111111111',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	campaign := domain.Campaign{ID: "campaign1172", Name: "Cross connection", TokenID: "erc1172", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := first.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	campaign.Enabled = true
	if _, err := second.UpdateCampaign(ctx, campaign); err == nil {
		t.Fatal("independent update enabled ERC20")
	}
	if _, err := second.UpdateCampaignWithAudit(ctx, campaign, "operator"); err == nil {
		t.Fatal("independent audited update enabled ERC20")
	}
	if err := second.SetCampaignEnabled(ctx, campaign.ID, true); err == nil {
		t.Fatal("independent enable bypassed authority")
	}
	got, err := first.GetCampaign(ctx, campaign.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign changed across connections: %+v %v", got, err)
	}
	var auditCount int
	if err := first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action IN ('campaign_update','campaign_enable_authority_revalidated')`, campaign.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 0 {
		t.Fatalf("rejected cross-connection activation produced %d audit entries", auditCount)
	}
}
