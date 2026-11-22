package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A replay must not consume the daily allowance again, and a different key
// must still be refused when the original claim exhausted that allowance.
func TestIter1655ReplayDoesNotDoubleChargeDailyBudget(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Now().UTC().Add(-time.Hour)
	end := start.Add(2 * time.Hour)
	create := func(id, key string) (string, *big.Int, bool, error) {
		c := testClaim(id)
		c.AmountWei = big.NewInt(5)
		c.CreatedAt = start.Add(time.Minute)
		c.UpdatedAt = c.CreatedAt
		saved, used, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudget(ctx, c, key, start, end, big.NewInt(5), []domain.ClaimStatus{c.Status})
		return saved.ID, used, exceeded, err
	}
	original, _, exceeded, err := create("iter1655-original", "iter1655-key")
	if err != nil || exceeded {
		t.Fatalf("first claim: exceeded=%v err=%v", exceeded, err)
	}
	replay, _, exceeded, err := create("iter1655-replay", "iter1655-key")
	if err != nil || exceeded || replay != original {
		t.Fatalf("replay: id=%s exceeded=%v err=%v", replay, exceeded, err)
	}
	_, used, exceeded, err := create("iter1655-extra", "iter1655-extra-key")
	if err != nil || !exceeded || used == nil || used.Cmp(big.NewInt(5)) != 0 {
		t.Fatalf("new key exceeded=%v used=%v err=%v", exceeded, used, err)
	}
	if _, err := s.GetClaim(ctx, "iter1655-extra"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("over-budget claim persisted: %v", err)
	}
}
