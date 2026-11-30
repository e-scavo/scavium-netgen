package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4638ActivationRejectsMissingCatalogToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	for _, tc := range []struct {
		id, token string
		allowed   bool
	}{{"missing4638", "missing-token4638", false}, {"native4638", "native", true}} {
		c, err := s.CreateCampaign(ctx, domain.Campaign{ID: tc.id, Name: tc.id, TokenID: tc.token, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
		if err != nil {
			t.Fatal(err)
		}
		err = s.SetCampaignEnabled(ctx, c.ID, true)
		if tc.allowed && err != nil {
			t.Fatalf("native activation: %v", err)
		}
		if !tc.allowed && err == nil {
			t.Fatal("orphan catalog token activated")
		}
		got, err := s.GetCampaign(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Enabled != tc.allowed {
			t.Fatalf("campaign %s enabled=%v", tc.id, got.Enabled)
		}
	}
}

func TestCampaign4639ActivationAfterCatalogRegistration(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "catalog4639", Name: "catalog4639", TokenID: "catalog-token4639", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("orphan token activated")
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('catalog-token4639','NATIVE','Native','native','',18,'1','1',1,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatalf("valid catalog token blocked: %v", err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM faucet_tokens WHERE id='catalog-token4639'`); err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("removed catalog token activated")
	}
}
