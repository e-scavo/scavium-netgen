package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3497PositiveBudgetMustCountInsertedStatus(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "membership.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	wrong := []domain.ClaimStatus{domain.ClaimStatusFailed}
	right := []domain.ClaimStatus{domain.ClaimStatusQueued}
	for _, route := range []string{"campaign-aware-daily", "legacy-daily", "campaign-only"} {
		t.Run(route, func(t *testing.T) {
			c := testClaim("membership-" + route)
			c.TokenID = "native"
			c.AmountWei = big.NewInt(2)
			var campaignBudget *big.Int
			var dailyBudget *big.Int
			if route == "campaign-only" {
				c.CampaignID = "membership-campaign"
				_, err := s.CreateCampaign(ctx, domain.Campaign{ID: c.CampaignID, Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true, BudgetWei: big.NewInt(10)})
				if err != nil {
					t.Fatal(err)
				}
				campaignBudget = big.NewInt(10)
			} else {
				dailyBudget = big.NewInt(10)
			}
			if route == "legacy-daily" {
				_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, start, end, dailyBudget, wrong)
				if err == nil {
					t.Fatal("wrong accounting statuses accepted")
				}
			} else {
				_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, dailyBudget, c.CampaignID, campaignBudget, wrong)
				if e != nil || reason != "invalid_budget_statuses" {
					t.Fatalf("wrong accounting statuses accepted: %s %v", reason, e)
				}
			}
			var count int
			if e := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", c.ID).Scan(&count); e != nil || count != 0 {
				t.Fatalf("rejected claim persisted: %d %v", count, e)
			}
			if route == "legacy-daily" {
				_, _, exceeded, e := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, start, end, dailyBudget, right)
				if e != nil || exceeded {
					t.Fatalf("valid statuses rejected: %v %v", exceeded, e)
				}
			} else {
				_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, dailyBudget, c.CampaignID, campaignBudget, right)
				if e != nil || reason != "" {
					t.Fatalf("valid statuses rejected: %s %v", reason, e)
				}
			}
		})
	}
}
