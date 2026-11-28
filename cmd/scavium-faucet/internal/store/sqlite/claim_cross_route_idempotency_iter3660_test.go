package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A retry through a different public writer must never create a second payout.
func TestClaim3660CrossRouteIdempotency(t *testing.T) {
	for _, first := range []string{"direct", "budget"} {
		t.Run(first, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Now().UTC()
			original := testClaim("iter3660-" + first)
			original.TokenID = "native"
			original.AmountWei = big.NewInt(4)
			original.CreatedAt, original.UpdatedAt = now, now
			key := "cross-route-3660-" + first
			budget := func(c domain.Claim) (domain.Claim, error) {
				saved, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, key, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(5), []domain.ClaimStatus{domain.ClaimStatusQueued})
				return saved, err
			}
			var saved domain.Claim
			var err error
			if first == "direct" {
				saved, err = s.CreateClaimWithIdempotency(ctx, original, key)
			} else {
				saved, err = budget(original)
			}
			if err != nil {
				t.Fatal(err)
			}
			replay := original
			replay.ID = original.ID + "-retry"
			if first == "direct" {
				_, err = budget(replay)
			} else {
				_, err = s.CreateClaimWithIdempotency(ctx, replay, key)
			}
			if err != nil {
				t.Fatalf("cross route replay: %v", err)
			}
			got, err := s.GetClaimByIdempotencyKey(ctx, key)
			if err != nil || got.ID != saved.ID {
				t.Fatalf("original not retained: %+v %v", got, err)
			}
			if _, err = s.GetClaim(ctx, replay.ID); err == nil {
				t.Fatal("duplicate payout persisted")
			}
			conflicting := replay
			conflicting.AmountWei = big.NewInt(5)
			if first == "direct" {
				_, err = budget(conflicting)
			} else {
				_, err = s.CreateClaimWithIdempotency(ctx, conflicting, key)
			}
			if err == nil {
				t.Fatal("cross-route conflicting replay accepted")
			}
		})
	}
}
