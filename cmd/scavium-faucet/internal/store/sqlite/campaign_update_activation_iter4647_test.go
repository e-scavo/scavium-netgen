package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4647UpdateCannotActivateOrphanCatalog(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4647", Name: "campaign4647", TokenID: "missing4647", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	c.Enabled = true
	if _, err = s.UpdateCampaign(ctx, c); err == nil {
		t.Fatal("direct update activated missing token")
	}
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator4647"); err == nil {
		t.Fatal("audited update activated missing token")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign changed: %+v %v", got, err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('missing4647','N','Native','native','',18,'1','1',1,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateCampaign(ctx, c); err != nil {
		t.Fatalf("direct valid activation: %v", err)
	}
	c.Enabled = false
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator4647"); err != nil {
		t.Fatalf("audited disable: %v", err)
	}
	c.Enabled = true
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator4647"); err != nil {
		t.Fatalf("audited valid activation: %v", err)
	}
}

func TestCampaign4648UpdateRejectsDisabledOrUnknownCatalog(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4648", Name: "campaign4648", TokenID: "token4648", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('token4648','N','Native','native','',18,'1','1',0,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c.Enabled = true
	for _, typ := range []string{"native", "unknown", "erc20"} {
		if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET token_type=?,enabled=? WHERE id='token4648'`, typ, map[bool]int{true: 1, false: 0}[typ != "native"]); err != nil {
			t.Fatal(err)
		}
		if _, err = s.UpdateCampaign(ctx, c); err == nil {
			t.Fatalf("direct accepted %s", typ)
		}
		if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator4648"); err == nil {
			t.Fatalf("audited accepted %s", typ)
		}
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("invalid campaign state %+v %v", got, err)
	}
}
