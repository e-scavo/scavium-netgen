package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A damaged or unrecognized catalog type must never authorize campaign activation.
func TestCampaign4641ActivationRejectsUnknownCatalogType(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4641", Name: "campaign4641", TokenID: "token4641", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('token4641','T','Token','unknown','',18,'1','1',1,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("unknown catalog token type activated campaign")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled {
		t.Fatal("campaign enabled despite invalid catalog type")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET token_type='native' WHERE id='token4641'`); err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatalf("valid native token should activate: %v", err)
	}
}

func TestCampaign4642ActivationRequiresEnabledNativeCatalogToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4642", Name: "campaign4642", TokenID: "token4642", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES ('token4642','T','Token','native','',18,'1','1',0,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("disabled token activated campaign")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1,token_type='erc20' WHERE id='token4642'`); err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("erc20 token activated native campaign")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET token_type='native' WHERE id='token4642'`); err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatalf("valid catalog token blocked: %v", err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatalf("disable campaign: %v", err)
	}
}
