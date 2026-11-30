package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A metadata-only catalog update must not bypass a campaign's revocation
// interlock; neither direct nor audited updates may disable an active token.
func TestRevocation4716CatalogUpdateInterlock(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token4716", Symbol: "T", Name: "Original", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "camp4716", Name: "Campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatal(err)
	}
	token.Enabled = false
	if _, err = s.UpdateFaucetToken(ctx, token); err == nil {
		t.Fatal("direct update bypassed active campaign interlock")
	}
	if _, err = s.UpdateFaucetTokenWithAudit(ctx, token, "admin"); err == nil {
		t.Fatal("audited update bypassed active campaign interlock")
	}
	persisted, err := s.GetFaucetToken(ctx, token.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !persisted.Enabled {
		t.Fatal("failed update revoked active token")
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateFaucetToken(ctx, token); err != nil {
		t.Fatalf("revocation after campaign disable: %v", err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("reactivated campaign after catalog update revocation")
	}
}

// Catalog mutation and campaign activation must serialize at the database
// boundary even when they originate from separate Store connections.
func TestRevocation4717CatalogUpdateActivationRace(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	var seq int
	var name, path string
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token4717", Symbol: "T", Name: "Original", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "camp4717", Name: "Campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if err = s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
			t.Fatal(err)
		}
		token.Enabled = true
		if _, err = s.UpdateFaucetToken(ctx, token); err != nil {
			t.Fatal(err)
		}
		token.Enabled = false
		start := make(chan struct{})
		done := make(chan struct{}, 2)
		go func() { <-start; _, _ = other.UpdateFaucetToken(ctx, token); done <- struct{}{} }()
		go func() { <-start; _ = s.SetCampaignEnabled(ctx, c.ID, true); done <- struct{}{} }()
		close(start)
		<-done
		<-done
		persisted, err := s.GetFaucetToken(ctx, token.ID)
		if err != nil {
			t.Fatal(err)
		}
		campaign, err := s.GetCampaign(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if !persisted.Enabled && campaign.Enabled {
			t.Fatalf("iteration %d: catalog update bypassed campaign authority", i)
		}
	}
}
