package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A retry crossing the campaign-aware and catalog-aware writers must retain
// the original claim and must not charge the same token budget twice.
func TestClaim3663CampaignCatalogCrossRouteReplay(t *testing.T) {
	for _, first := range []string{"campaign", "catalog"} {
		t.Run(first, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			start, end := now.Add(-time.Hour), now.Add(time.Hour)
			statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
			c := testClaim("iter3663-" + first)
			c.TokenID = "native"
			c.AmountWei = big.NewInt(4)
			c.CreatedAt = now
			c.UpdatedAt = now
			key := "iter3663-key-" + first
			write := func(route string, claim domain.Claim) (domain.Claim, string, error) {
				if route == "campaign" {
					saved, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, key, "native", start, end, big.NewInt(5), "", nil, statuses)
					return saved, reason, err
				}
				saved, _, reason, err := s.CreateClaimWithCatalogBudget(ctx, claim, key, "native", start, end, big.NewInt(5), "", nil, statuses, true)
				return saved, reason, err
			}
			saved, reason, err := write(first, c)
			if err != nil || reason != "" {
				t.Fatalf("first: %v %q", err, reason)
			}
			other := "campaign"
			if first == "campaign" {
				other = "catalog"
			}
			retry := c
			retry.ID = c.ID + "-retry"
			got, reason, err := write(other, retry)
			if err != nil || reason != "" {
				t.Fatalf("retry: %v %q", err, reason)
			}
			if got.ID != saved.ID {
				t.Fatalf("replay changed ID: %q vs %q", got.ID, saved.ID)
			}
			if _, err := s.GetClaim(ctx, retry.ID); err == nil {
				t.Fatal("duplicate claim persisted")
			}
			used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
			if err != nil || used.Cmp(big.NewInt(4)) != 0 {
				t.Fatalf("usage %v: %v", used, err)
			}
			conflict := retry
			conflict.AmountWei = big.NewInt(5)
			_, reason, err = write(other, conflict)
			if err == nil && reason == "" {
				t.Fatal("conflicting replay accepted")
			}
		})
	}
}
