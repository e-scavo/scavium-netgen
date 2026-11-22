package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"
)

// Concurrent writers must not turn a single idempotency key into two payouts.
// Each goroutine uses its own request object to avoid sharing mutable amounts.
func TestIter1654ConcurrentIdempotencySingleWinner(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	const workers = 12
	type result struct {
		id  string
		err error
	}
	results := make(chan result, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := testClaim("iter1654-" + string(rune('a'+i)))
			c.AmountWei = big.NewInt(5)
			got, err := s.CreateClaimWithIdempotency(context.Background(), c, "iter1654-key")
			results <- result{id: got.ID, err: err}
		}(i)
	}
	wg.Wait()
	close(results)
	var winner string
	for r := range results {
		if r.err != nil {
			t.Fatalf("concurrent replay failed: %v", r.err)
		}
		if winner == "" {
			winner = r.id
		}
		if r.id != winner {
			t.Fatalf("two claims under one key: %q vs %q", winner, r.id)
		}
	}
}
