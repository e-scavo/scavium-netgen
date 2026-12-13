package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestClaim3508NewApprovalRequiresKnownState covers both writers without a
// positive cap, where budget-state membership cannot incidentally validate it.
func TestClaim3508NewApprovalRequiresKnownState(t *testing.T) {
	for _, route := range []string{"modern", "legacy"} {
		t.Run(route, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "status.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			now := time.Now().UTC()
			start, end := now.Add(-time.Hour), now.Add(time.Hour)
			c := testClaim("unknown-state-" + route)
			c.TokenID = "native"
			c.Status = domain.ClaimStatus("unrecognized-state")
			c.AmountWei = big.NewInt(2)
			statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
			if route == "modern" {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, big.NewInt(0), "", nil, statuses)
				if err != nil || reason != "invalid_claim_status" {
					t.Fatalf("reason=%q err=%v", reason, err)
				}
			} else {
				_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, start, end, big.NewInt(0), statuses)
				if err == nil || exceeded {
					t.Fatalf("exceeded=%v err=%v", exceeded, err)
				}
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("count=%d err=%v", count, err)
			}
			c.Status = domain.ClaimStatusQueued
			if route == "modern" {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, big.NewInt(0), "", nil, statuses)
				if err != nil || reason != "" {
					t.Fatalf("valid reason=%q err=%v", reason, err)
				}
			} else {
				_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, start, end, big.NewInt(0), statuses)
				if err != nil || exceeded {
					t.Fatalf("valid exceeded=%v err=%v", exceeded, err)
				}
			}
		})
	}
}
