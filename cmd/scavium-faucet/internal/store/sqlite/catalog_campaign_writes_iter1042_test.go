package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCampaignWrites1042RejectDisabledCatalogTokenAcrossFourRoutes(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('blocked-1042','TKN','Token','native','',18,'1','1',0,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign-1042", Name: "Campaign", TokenID: "blocked-1042", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, c); err == nil {
		t.Fatal("direct creation enabled disabled token")
	}
	if _, err = s.CreateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited creation enabled disabled token")
	}
	c.Enabled = false
	if _, err = s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	c.Enabled = true
	if _, err = s.UpdateCampaign(ctx, c); err == nil {
		t.Fatal("direct update enabled disabled token")
	}
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator"); err == nil {
		t.Fatal("audited update enabled disabled token")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("failed writes modified campaign: %+v %v", got, err)
	}
	if err = s.SetFaucetTokenEnabled(ctx, "blocked-1042", true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateCampaignWithAudit(ctx, c, "operator"); err != nil {
		t.Fatalf("enabled token should permit audited activation: %v", err)
	}
	got, err = s.GetCampaign(ctx, c.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("audited activation missing: %+v %v", got, err)
	}
}

func TestCampaignCreation1042AllowsEnabledCatalogTokenAndUnaffectedNative(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('active-1042','TKN','Token','native','',18,'1','1',1,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, token string
		audited   bool
	}{
		{"direct-1042", "active-1042", false},
		{"audited-1042", "active-1042", true},
		{"native-1042", "native", false},
	} {
		c := domain.Campaign{ID: tc.id, Name: "Campaign", TokenID: tc.token, Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
		var created domain.Campaign
		if tc.audited {
			created, err = s.CreateCampaignWithAudit(ctx, c, "operator")
		} else {
			created, err = s.CreateCampaign(ctx, c)
		}
		if err != nil || !created.Enabled {
			t.Fatalf("%s: %+v %v", tc.id, created, err)
		}
	}
}
