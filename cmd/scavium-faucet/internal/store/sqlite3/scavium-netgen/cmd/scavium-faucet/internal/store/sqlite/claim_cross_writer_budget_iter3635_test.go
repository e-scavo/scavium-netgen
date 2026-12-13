package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"sync"
	"testing"
	"time"
)

// Both public daily-budget writers must share one serialized accounting limit.
func TestClaim3635ConcurrentGlobalAndTokenBudgetWriters(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "cross-writer.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	var wg sync.WaitGroup
	startGate := make(chan struct{})
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-startGate
			c := testClaim(fmt.Sprintf("cross-3635-%d", i))
			c.TokenID = "native"
			c.AmountWei = big.NewInt(4)
			c.CreatedAt = now
			c.UpdatedAt = now
			var exceeded bool
			var err error
			if i == 0 {
				_, _, exceeded, err = s.CreateClaimWithIdempotencyAndDailyBudget(context.Background(), c, c.ID, start, end, big.NewInt(5), statuses)
			} else {
				_, _, exceeded, err = s.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), c, c.ID, "native", start, end, big.NewInt(5), statuses)
			}
			if err != nil {
				results <- err
			} else if exceeded {
				results <- fmt.Errorf("exceeded")
			} else {
				results <- nil
			}
		}(i)
	}
	close(startGate)
	wg.Wait()
	close(results)
	successes, exceeded := 0, 0
	for err := range results {
		if err == nil {
			successes++
		} else if err.Error() == "exceeded" {
			exceeded++
		} else {
			t.Fatalf("writer: %v", err)
		}
	}
	if successes != 1 || exceeded != 1 {
		t.Fatalf("successes=%d exceeded=%d", successes, exceeded)
	}
	used, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("accounting: %v %v", used, err)
	}
}

func TestClaim3636CatalogBudgetRejectsBlankToken(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "catalog3636.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("catalog3636")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	c.CreatedAt = now
	c.UpdatedAt = now
	for _, token := range []string{"", " ", "\t"} {
		_, _, _, err = s.CreateClaimWithDailyCatalogBudget(context.Background(), c, c.ID, token, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(5), []domain.ClaimStatus{domain.ClaimStatusQueued}, true)
		if err == nil {
			t.Fatalf("blank token %q accepted", token)
		}
	}
	used, err := s.DailyClaimAmountWei(context.Background(), now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Sign() != 0 {
		t.Fatalf("unexpected write: %v %v", used, err)
	}
}
