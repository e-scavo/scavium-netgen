package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4653CreateActivationRequiresCatalog(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign4653", Name: "Campaign", TokenID: "missing4653", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err == nil {
		t.Fatal("direct creation activated orphan token")
	}
	if _, err := s.CreateCampaignWithAudit(ctx, c, "operator4653"); err == nil {
		t.Fatal("audited creation activated orphan token")
	}
	if _, err := s.GetCampaign(ctx, c.ID); err == nil {
		t.Fatal("rejected campaign persisted")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('missing4653','N','Native','native','',18,'1','1',1,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatalf("valid direct creation rejected: %v", err)
	}
	c.ID = "campaign4653audit"
	if _, err := s.CreateCampaignWithAudit(ctx, c, "operator4653"); err != nil {
		t.Fatalf("valid audited creation rejected: %v", err)
	}
}

func TestCampaign4654CreateRejectsDisabledAndUnknownCatalog(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('token4654','N','Native','native','',18,'1','1',0,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4654", Name: "Campaign", TokenID: "token4654", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	for _, typ := range []string{"native", "unknown", "erc20"} {
		enabled := 1
		if typ == "native" {
			enabled = 0
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET token_type=?,enabled=? WHERE id='token4654'`, typ, enabled); err != nil {
			t.Fatal(err)
		}
		if _, err := s.CreateCampaign(ctx, c); err == nil {
			t.Fatalf("direct accepted %s", typ)
		}
		if _, err := s.CreateCampaignWithAudit(ctx, c, "operator4654"); err == nil {
			t.Fatalf("audited accepted %s", typ)
		}
	}
	c.Enabled = false
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatalf("disabled campaign must remain creatable: %v", err)
	}
}
