package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"
)

// Two independent SQLite handles simulate separate workers sharing the same
// durable database. An idempotency key must not create two claims, including
// when the workers race instead of replaying sequentially.
func TestIter1656IdempotencyAcrossIndependentHandles(t *testing.T) {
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
	ctx := context.Background()
	stores := []*Store{first, second}
	type outcome struct {
		id  string
		err error
	}
	results := make(chan outcome, 2)
	var wg sync.WaitGroup
	for i, store := range stores {
		wg.Add(1)
		go func(i int, store *Store) {
			defer wg.Done()
			claim := testClaim("iter1656-worker-" + string(rune('a'+i)))
			claim.AmountWei = big.NewInt(7)
			got, err := store.CreateClaimWithIdempotency(ctx, claim, "iter1656-shared-key")
			results <- outcome{got.ID, err}
		}(i, store)
	}
	wg.Wait()
	close(results)
	var winner string
	for r := range results {
		if r.err != nil {
			t.Fatalf("independent handle error: %v", r.err)
		}
		if winner == "" {
			winner = r.id
		} else if winner != r.id {
			t.Fatalf("duplicate claim: %s != %s", winner, r.id)
		}
	}
	for _, store := range stores {
		persisted, err := store.GetClaimByIdempotencyKey(ctx, "iter1656-shared-key")
		if err != nil || persisted.ID != winner {
			t.Fatalf("cross-handle persisted claim: id=%s err=%v", persisted.ID, err)
		}
	}
}
