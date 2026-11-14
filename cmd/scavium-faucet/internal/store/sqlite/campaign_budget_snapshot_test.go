package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The budget supplied by the preflight is advisory: the transactional budget
// must reflect the currently persisted campaign, including newly added limits.
func TestClaimUsesCurrentCampaignBudgetNotStalePreflight(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "budget-race", Name: "Budget race", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := store.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	campaign.BudgetWei = big.NewInt(5)
	if _, err := store.UpdateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("budget-race-blocked")
	claim.CampaignID = campaign.ID
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(10)
	created, _, reason, err := store.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil {
		t.Fatal(err)
	}
	if reason != "campaign_budget_exceeded" || created.ID != "" {
		t.Fatalf("created=%+v reason=%q", created, reason)
	}
	if _, err := store.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("claim should not exist: %v", err)
	}
}
