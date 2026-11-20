package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// An ERC20 campaign requires a live authority recheck even when its catalog
// token is enabled and no approved registration exists.
func TestCampaign1170RejectUnverifiedERC20AcrossWriteRoutes(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('erc1170','E','Example','erc20','0x2222222222222222222222222222222222222222',18,'1','1',1,'','','0x1111111111111111111111111111111111111111',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "c1170", Name: "Test", TokenID: "erc1170", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, c); err == nil {
		t.Fatal("direct enabled ERC20 creation bypassed authority")
	}
	if _, err = s.CreateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited enabled ERC20 creation bypassed authority")
	}
	c.Enabled = false
	if _, err = s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.Enabled = true
	if _, err = s.UpdateCampaign(ctx, c); err == nil {
		t.Fatal("direct ERC20 update bypassed authority")
	}
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited ERC20 update bypassed authority")
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("direct ERC20 enable bypassed authority")
	}
	var auditCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target = ? AND action IN ('campaign_create','campaign_update')`, c.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 0 {
		t.Fatalf("rejected audited activation left %d audit records", auditCount)
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign changed: %+v %v", got, err)
	}
}
