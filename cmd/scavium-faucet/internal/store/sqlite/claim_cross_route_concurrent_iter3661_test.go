package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaim3661ConcurrentCrossRouteSameKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	now := time.Now().UTC()
	base := testClaim("iter3661-first")
	base.TokenID = "native"
	base.AmountWei = big.NewInt(4)
	base.CreatedAt, base.UpdatedAt = now, now
	other := base
	other.ID = "iter3661-second"
	key := "iter3661-shared"
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := s.CreateClaimWithIdempotency(context.Background(), base, key)
		errs <- err
	}()
	go func() {
		defer wg.Done()
		_, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), other, key, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(5), []domain.ClaimStatus{domain.ClaimStatusQueued})
		errs <- err
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("cross route race: %v", err)
		}
	}
	saved, err := s.GetClaimByIdempotencyKey(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID != base.ID && saved.ID != other.ID {
		t.Fatalf("unexpected winner %s", saved.ID)
	}
	loser := base.ID
	if saved.ID == base.ID {
		loser = other.ID
	}
	if _, err = s.GetClaim(context.Background(), loser); err == nil {
		t.Fatal("losing concurrent claim persisted")
	}
	usage, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || usage.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("duplicate budget usage %v err %v", usage, err)
	}
}
