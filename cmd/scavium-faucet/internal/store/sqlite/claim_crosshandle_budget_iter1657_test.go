package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A daily allowance is shared by independent handles, not just synchronized
// within one Store instance. A concurrent admission must never overdraw it.
func TestIter1657DailyBudgetAcrossIndependentHandles(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var filename string
	if err := first.db.QueryRow("PRAGMA database_list").Scan(new(int), new(string), &filename); err != nil {
		t.Fatal(err)
	}
	second, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	start := time.Now().UTC().Add(-time.Hour)
	end := start.Add(2 * time.Hour)
	type outcome struct {
		id       string
		exceeded bool
		err      error
	}
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	for i, store := range []*Store{first, second} {
		wg.Add(1)
		go func(i int, store *Store) {
			defer wg.Done()
			claim := testClaim("iter1657-worker-" + string(rune('a'+i)))
			claim.AmountWei = big.NewInt(7)
			claim.CreatedAt = start.Add(time.Minute)
			claim.UpdatedAt = claim.CreatedAt
			got, _, exceeded, err := store.CreateClaimWithIdempotencyAndDailyBudget(context.Background(), claim, "iter1657-key-"+string(rune('a'+i)), start, end, big.NewInt(7), []domain.ClaimStatus{claim.Status})
			results <- outcome{got.ID, exceeded, err}
		}(i, store)
	}
	wg.Wait()
	close(results)
	admitted, rejected := 0, 0
	for r := range results {
		if r.err != nil {
			t.Fatalf("cross-handle budget operation: %v", r.err)
		}
		if r.exceeded {
			rejected++
		} else if r.id != "" {
			admitted++
		} else {
			t.Fatal("neither admitted nor rejected")
		}
	}
	if admitted != 1 || rejected != 1 {
		t.Fatalf("budget overdraw or underutilization: admitted=%d rejected=%d", admitted, rejected)
	}
}
