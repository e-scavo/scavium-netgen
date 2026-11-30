package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A compensating delete must not erase the token or campaign while durable
// references exist, even after the active campaign has been disabled.
func TestRevocation4719DeleteCannotEraseReferencedAuthority(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	tok, err := s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: "token4719", Symbol: "T", Name: "Token", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "camp4719", Name: "Campaign", TokenID: tok.ID, Scope: domain.CampaignScopePublic, CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteFaucetToken(ctx, tok.ID); err == nil {
		t.Fatal("deleted token referenced by active campaign")
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteFaucetToken(ctx, tok.ID); err == nil {
		t.Fatal("deleted token referenced by disabled campaign")
	}
	if err = s.DeleteCampaign(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteFaucetToken(ctx, tok.ID); err != nil {
		t.Fatalf("unused token should be removable: %v", err)
	}
}

// Deleting an audited campaign must never remove its durable audit trail.
func TestRevocation4720AuditedCampaignCannotBeCompensated(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "camp4720", Name: "Campaign", Scope: domain.CampaignScopePublic, CreatedAt: time.Now().UTC()}, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteCampaign(ctx, c.ID); err == nil {
		t.Fatal("deleted audited campaign")
	}
	if _, err = s.GetCampaign(ctx, c.ID); err != nil {
		t.Fatalf("audited campaign missing: %v", err)
	}
}
