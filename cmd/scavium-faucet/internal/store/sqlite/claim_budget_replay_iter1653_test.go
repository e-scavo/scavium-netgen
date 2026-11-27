package sqlite

import (
	"context"
	"errors"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Idempotency is the same contract whether the caller uses the bare insert,
// daily-budget admission, or the combined campaign/daily-budget admission.
func TestIter1653BudgetReplayNormalizesNilAndZero(t *testing.T) {
	for _, mode := range []string{"daily", "combined"} {
		for _, nilFirst := range []bool{true, false} {
			t.Run(mode+map[bool]string{true: "_nil_first", false: "_zero_first"}[nilFirst], func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				ctx := context.Background()
				start := time.Now().UTC().Add(-time.Hour)
				end := start.Add(2 * time.Hour)
				create := func(id string, amount *big.Int) (string, error) {
					c := testClaim(id)
					c.TokenID = "SCV"
					c.AmountWei = amount
					c.CreatedAt = start.Add(time.Minute)
					c.UpdatedAt = c.CreatedAt
					if mode == "daily" {
						saved, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudget(ctx, c, "iter1653-key", start, end, big.NewInt(100), []domain.ClaimStatus{c.Status})
						return saved.ID, err
					}
					saved, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "iter1653-key", c.TokenID, start, end, big.NewInt(100), "", nil, []domain.ClaimStatus{c.Status})
					if reason != "" {
						t.Fatalf("unexpected admission reason: %s", reason)
					}
					return saved.ID, err
				}
				first := big.NewInt(0)
				second := (*big.Int)(nil)
				if nilFirst {
					first = nil
					second = big.NewInt(0)
				}
				original, err := create("iter1653-original", first)
				if err != nil {
					t.Fatal(err)
				}
				replay, err := create("iter1653-replay", second)
				if err != nil {
					t.Fatal(err)
				}
				if replay != original {
					t.Fatalf("replay created different claim: %q vs %q", replay, original)
				}
				if _, err := s.GetClaim(ctx, "iter1653-replay"); !errors.Is(err, ErrNotFound) {
					t.Fatalf("duplicate claim persisted: %v", err)
				}
			})
		}
	}
}
