package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestDirectCampaignActivation1041RejectsDisabledCatalogToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	// Use a direct catalog fixture to test the store-level invariant independently
	// of administrative creation and on-chain authority verification.
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, source, metadata, owner_address, created_at, updated_at) VALUES ('disabled-1041','TKN','Token','native','',18,'1','1',0,'','','',?,?)`, formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1041", Name: "Test", TokenID: "disabled-1041", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err == nil {
		t.Fatal("enabled campaign against disabled catalog token")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil || got.Enabled {
		t.Fatalf("campaign unexpectedly enabled: %+v %v", got, err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, "disabled-1041", true); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatalf("enabled catalog token should permit native campaign: %v", err)
	}
}

func TestDirectActivation1041RejectsInvalidContext(t *testing.T) {
	var s *Store
	if err := s.SetCampaignEnabled(context.Background(), "x", true); err == nil {
		t.Fatal("nil store accepted")
	}
	if err := s.SetFaucetTokenEnabled(context.Background(), "x", true); err == nil {
		t.Fatal("nil store accepted")
	}
	s = openTempStore(t)
	defer s.Close()
	if err := s.SetCampaignEnabled(nil, "x", true); err == nil {
		t.Fatal("nil context accepted")
	}
	if err := s.SetFaucetTokenEnabled(nil, "x", true); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.SetCampaignEnabled(ctx, "x", true); !errors.Is(err, context.Canceled) {
		t.Fatalf("campaign cancellation: %v", err)
	}
	if err := s.SetFaucetTokenEnabled(ctx, "x", true); !errors.Is(err, context.Canceled) {
		t.Fatalf("token cancellation: %v", err)
	}
}
