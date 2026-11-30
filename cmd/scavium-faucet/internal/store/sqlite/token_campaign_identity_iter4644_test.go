package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestToken4644ActiveCampaignPreservesCatalogIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	token := domain.FaucetTokenCatalogEntry{ID: "token4644", Symbol: "T", Name: "Token", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(1), Enabled: true}
	var err error
	token, err = s.CreateFaucetToken(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign4644", Name: "campaign4644", TokenID: token.ID, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, true); err != nil {
		t.Fatal(err)
	}
	token.Type = domain.TokenType("unknown")
	if _, err = s.UpdateFaucetToken(ctx, token); err == nil {
		t.Fatal("direct update changed active catalog type")
	}
	if _, err = s.UpdateFaucetTokenWithAudit(ctx, token, "admin"); err == nil {
		t.Fatal("audited update changed active catalog type")
	}
	saved, err := s.GetFaucetToken(ctx, token.ID)
	if err != nil || saved.Type != domain.TokenTypeNative {
		t.Fatalf("catalog changed: %+v %v", saved, err)
	}
	token.Type = domain.TokenTypeNative
	token.Name = "Safe update"
	if _, err = s.UpdateFaucetToken(ctx, token); err != nil {
		t.Fatalf("safe metadata update blocked: %v", err)
	}
	if err = s.SetCampaignEnabled(ctx, c.ID, false); err != nil {
		t.Fatal(err)
	}
	token.Type = domain.TokenType("unknown")
	if _, err = s.UpdateFaucetToken(ctx, token); err != nil {
		t.Fatalf("inactive campaign should not lock type: %v", err)
	}
}
