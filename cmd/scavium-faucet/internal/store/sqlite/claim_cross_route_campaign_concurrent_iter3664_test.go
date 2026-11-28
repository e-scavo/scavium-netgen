package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaim3664ConcurrentCampaignCatalogSameKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	key := "iter3664-shared"
	gate := make(chan struct{})
	errors := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-gate
			c := testClaim("iter3664-claim-" + string(rune('a'+i)))
			c.TokenID = "native"
			c.AmountWei = big.NewInt(4)
			c.CreatedAt = now
			c.UpdatedAt = now
			if i == 0 {
				_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(context.Background(), c, key, "native", start, end, big.NewInt(5), "", nil, statuses)
				if err == nil && reason != "" {
					err = &crossRouteReason3664{reason}
				}
				errors <- err
				return
			}
			_, _, reason, err := s.CreateClaimWithCatalogBudget(context.Background(), c, key, "native", start, end, big.NewInt(5), "", nil, statuses, true)
			if err == nil && reason != "" {
				err = &crossRouteReason3664{reason}
			}
			errors <- err
		}(i)
	}
	close(gate)
	wg.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatalf("cross-route race: %v", err)
		}
	}
	saved, err := s.GetClaimByIdempotencyKey(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID != "iter3664-claim-a" && saved.ID != "iter3664-claim-b" {
		t.Fatalf("unexpected claim %q", saved.ID)
	}
	other := "iter3664-claim-a"
	if saved.ID == other {
		other = "iter3664-claim-b"
	}
	if _, err := s.GetClaim(context.Background(), other); err == nil {
		t.Fatal("loser persisted")
	}
	used, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("usage=%v err=%v", used, err)
	}
}

type crossRouteReason3664 struct{ reason string }

func (e *crossRouteReason3664) Error() string { return e.reason }
