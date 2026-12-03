package sqlite

import (
	"context"
	"fmt"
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
	// Each race uses a fresh token/campaign pair. Re-enabling a token
	// revoked in an earlier round is forbidden by verified authority policy:
	// doing that as test setup is not a valid simulation of concurrency.
	for i := 0; i < 20; i++ {
		tokenID := fmt.Sprintf("token4717-%02d", i)
		campaignID := fmt.Sprintf("camp4717-%02d", i)
		token, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: tokenID, Symbol: "T", Name: "Original", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
		if err != nil {
			t.Fatal(err)
		}
		c, err := s.CreateCampaign(ctx, domain.Campaign{ID: campaignID, Name: "Campaign", TokenID: token.ID, Scope: domain.CampaignScopePublic, Enabled: false, CreatedAt: time.Now().UTC()})
		if err != nil {
			t.Fatal(err)
		}
		token.Enabled = false
		start := make(chan struct{})
		done := make(chan error, 2)
		go func() { <-start; _, e := other.UpdateFaucetToken(ctx, token); done <- e }()
		go func() { <-start; done <- s.SetCampaignEnabled(ctx, c.ID, true) }()
		close(start)
		first, second := <-done, <-done
		if first != nil && second != nil {
			t.Fatalf("iteration %d: both race paths failed: %v / %v", i, first, second)
		}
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
