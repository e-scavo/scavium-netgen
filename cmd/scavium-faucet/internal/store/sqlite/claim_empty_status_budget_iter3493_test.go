package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3493ActiveBudgetRequiresAccountingStatuses(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "status.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, route := range []string{"campaign-aware", "legacy"} {
		t.Run(route, func(t *testing.T) {
			c := testClaim("empty-status-" + route)
			c.TokenID = "native"
			c.AmountWei = big.NewInt(2)
			start, end := now.Add(-time.Hour), now.Add(time.Hour)
			if route == "campaign-aware" {
				_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, big.NewInt(10), "", nil, nil)
				if e != nil || reason != "invalid_budget_statuses" {
					t.Fatalf("unexpected result %q %v", reason, e)
				}
			} else {
				_, _, _, e := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, start, end, big.NewInt(10), nil)
				if e == nil {
					t.Fatal("empty status filter accepted")
				}
			}
			var count int
			if e := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", c.ID).Scan(&count); e != nil || count != 0 {
				t.Fatalf("rejected claim persisted count=%d err=%v", count, e)
			}
			// The guard must not block a properly scoped accounting policy.
			statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
			if route == "campaign-aware" {
				_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, big.NewInt(10), "", nil, statuses)
				if e != nil || reason != "" {
					t.Fatalf("valid accounting rejected %q %v", reason, e)
				}
			} else {
				_, _, exceeded, e := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, start, end, big.NewInt(10), statuses)
				if e != nil || exceeded {
					t.Fatalf("valid accounting rejected %v %v", exceeded, e)
				}
			}
		})
	}
}

func TestClaim3495CampaignOnlyBudgetRequiresAccountingStatuses(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "campaign-status.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	_, err = s.CreateCampaign(ctx, domain.Campaign{ID: "campaign3495", Name: "Campaign", Scope: domain.CampaignScopePublic, Enabled: true, BudgetWei: big.NewInt(10)})
	if err != nil {
		t.Fatal(err)
	}
	c := testClaim("campaign-status3495")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	c.CampaignID = "campaign3495"
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, nil, c.CampaignID, nil, nil)
	if err != nil || reason != "invalid_budget_statuses" {
		t.Fatalf("campaign cap bypass %q %v", reason, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected campaign persisted count=%d err=%v", count, err)
	}
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, nil, c.CampaignID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("valid campaign rejected %q %v", reason, err)
	}
}
