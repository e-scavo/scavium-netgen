package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"
)

// Iter1071: independent SQLite handles race for an expired lease. Exactly one
// successor may commit; losing contenders cannot renew or release its fence.
func TestFence1071ConcurrentTakeoverSingleWinner(t *testing.T) {
	path := testDatabasePath(t, "takeover-race-1071.db")
	seed, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	ctx := context.Background()
	initial, err := seed.AcquireReconciliationFence(ctx, "initial-1071", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seed.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	const contenders = 6
	type outcome struct {
		token *ReconciliationFence
		err   error
	}
	results := make(chan outcome, contenders)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < contenders; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s, err := Open(path)
			if err != nil {
				results <- outcome{err: err}
				return
			}
			defer s.Close()
			<-start
			token, err := s.AcquireReconciliationFence(ctx, "contender-1071-"+string(rune('a'+i)), time.Minute)
			results <- outcome{token, err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	winners := 0
	var winner *ReconciliationFence
	for result := range results {
		if result.err == nil {
			winners++
			winner = result.token
		}
	}
	if winners != 1 || winner == nil {
		t.Fatalf("expected one takeover winner, got %d", winners)
	}
	if winner.Generation != initial.Generation+1 {
		t.Fatalf("unexpected generation %d", winner.Generation)
	}
	if err := seed.validateReconciliationFenceRead321(ctx, *initial); err == nil {
		t.Fatal("old owner survived takeover")
	}
	if err := seed.validateReconciliationFenceRead321(ctx, *winner); err != nil {
		t.Fatal(err)
	}
	if err := seed.ReleaseReconciliationFence(ctx, *winner); err != nil {
		t.Fatal(err)
	}
}
