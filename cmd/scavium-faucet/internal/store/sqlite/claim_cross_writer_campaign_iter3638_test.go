package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A campaign-aware approval and the legacy token writer must serialize
// against the same daily token budget, even with different API entry points.
func TestClaim3638CampaignAndLegacyTokenWriterShareDailyLimit(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "cross-campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	gate := make(chan struct{})
	results := make(chan string, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-gate
			c := testClaim(fmt.Sprintf("cross-campaign-3638-%d", i))
			c.TokenID = "native"
			c.AmountWei = big.NewInt(4)
			c.CreatedAt = now
			c.UpdatedAt = now
			if i == 0 {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(context.Background(), c, c.ID, "native", start, end, big.NewInt(5), "", nil, statuses)
				if err != nil {
					results <- "error: " + err.Error()
				} else if reason == "daily_budget_exceeded" {
					results <- "exceeded"
				} else if reason != "" {
					results <- "reason: " + reason
				} else {
					results <- "accepted"
				}
			} else {
				_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), c, c.ID, "native", start, end, big.NewInt(5), statuses)
				if err != nil {
					results <- "error: " + err.Error()
				} else if exceeded {
					results <- "exceeded"
				} else {
					results <- "accepted"
				}
			}
		}(i)
	}
	close(gate)
	wg.Wait()
	close(results)
	accepted, exceeded := 0, 0
	for r := range results {
		switch r {
		case "accepted":
			accepted++
		case "exceeded":
			exceeded++
		default:
			t.Fatalf("writer result: %s", r)
		}
	}
	if accepted != 1 || exceeded != 1 {
		t.Fatalf("accepted=%d exceeded=%d", accepted, exceeded)
	}
	used, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("used=%v err=%v", used, err)
	}
}

// The catalog writer and campaign-aware writer cannot independently spend
// the same token cap. Both paths must observe the same committed approvals.
func TestClaim3639CatalogAndCampaignWriterShareDailyLimit(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "cross-catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	gate := make(chan struct{})
	results := make(chan string, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-gate
			c := testClaim(fmt.Sprintf("cross-catalog-3639-%d", i))
			c.TokenID = "native"
			c.AmountWei = big.NewInt(4)
			c.CreatedAt = now
			c.UpdatedAt = now
			if i == 0 {
				_, _, reason, err := s.CreateClaimWithCatalogBudget(context.Background(), c, c.ID, "native", start, end, big.NewInt(5), "", nil, statuses, true)
				if err != nil {
					results <- "error: " + err.Error()
				} else if reason == "daily_budget_exceeded" {
					results <- "exceeded"
				} else if reason != "" {
					results <- "reason: " + reason
				} else {
					results <- "accepted"
				}
			} else {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(context.Background(), c, c.ID, "native", start, end, big.NewInt(5), "", nil, statuses)
				if err != nil {
					results <- "error: " + err.Error()
				} else if reason == "daily_budget_exceeded" {
					results <- "exceeded"
				} else if reason != "" {
					results <- "reason: " + reason
				} else {
					results <- "accepted"
				}
			}
		}(i)
	}
	close(gate)
	wg.Wait()
	close(results)
	accepted, exceeded := 0, 0
	for r := range results {
		switch r {
		case "accepted":
			accepted++
		case "exceeded":
			exceeded++
		default:
			t.Fatalf("writer result: %s", r)
		}
	}
	if accepted != 1 || exceeded != 1 {
		t.Fatalf("accepted=%d exceeded=%d", accepted, exceeded)
	}
	used, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("used=%v err=%v", used, err)
	}
}
