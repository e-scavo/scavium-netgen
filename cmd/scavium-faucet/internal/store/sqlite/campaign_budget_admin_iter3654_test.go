package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A budget edit must not retroactively invalidate committed campaign usage.
func TestCampaign3654AdminBudgetCannotFallBelowCommittedUsage(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	campaign := domain.Campaign{ID: "admin-budget-3654", Name: "Budget", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), Enabled: true, CreatedAt: now, UpdatedAt: now}
	created, err := s.CreateCampaign(ctx, campaign)
	if err != nil {
		t.Fatal(err)
	}
	claim := testClaim("admin-budget-3654-claim")
	claim.TokenID = "native"
	claim.CampaignID = campaign.ID
	claim.AmountWei = big.NewInt(7)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), campaign.ID, big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("claim reason=%q err=%v", reason, err)
	}
	created.BudgetWei = big.NewInt(6)
	if _, err = s.UpdateCampaignWithAudit(ctx, created, "operator"); err == nil {
		t.Fatal("audited budget reduction accepted")
	}
	if _, err = s.UpdateCampaign(ctx, created); err == nil {
		t.Fatal("unaudited budget reduction accepted")
	}
	persisted, err := s.GetCampaign(ctx, campaign.ID)
	if err != nil || persisted.BudgetWei.Cmp(big.NewInt(10)) != 0 {
		t.Fatalf("budget changed: %v %v", persisted.BudgetWei, err)
	}
	created.BudgetWei = big.NewInt(7)
	if _, err = s.UpdateCampaignWithAudit(ctx, created, "operator"); err != nil {
		t.Fatalf("exact budget rejected: %v", err)
	}
}

func TestCampaign3655CannotChangeTokenAfterClaim(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	c := domain.Campaign{ID: "admin-token-3655", Name: "Token", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now}
	created, err := s.CreateCampaign(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	claim := testClaim("admin-token-3655-claim")
	claim.TokenID = "native"
	claim.CampaignID = c.ID
	claim.AmountWei = big.NewInt(1)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, claim.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), c.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("claim: %q %v", reason, err)
	}
	created.TokenID = "another-token"
	if _, err = s.UpdateCampaignWithAudit(ctx, created, "operator"); err == nil {
		t.Fatal("audited token mutation accepted")
	}
	if _, err = s.UpdateCampaign(ctx, created); err == nil {
		t.Fatal("token mutation accepted")
	}
	persisted, err := s.GetCampaign(ctx, c.ID)
	if err != nil || persisted.TokenID != "" {
		t.Fatalf("persisted token=%q err=%v", persisted.TokenID, err)
	}
}
