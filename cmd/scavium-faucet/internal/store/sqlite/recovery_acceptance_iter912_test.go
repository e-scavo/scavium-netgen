package sqlite

import (
	"context"
	"sync"
	"testing"
	"time"
)

// TestRecovery912ContendedFenceSingleWinner tests the durable lease as a
// database-wide mutual exclusion primitive. Every contender uses its own
// SQLite handle, not a shared Go mutex. SQLite busy errors are safe losses.
func TestRecovery912ContendedFenceSingleWinner(t *testing.T) {
	ctx := context.Background()
	seed, claim := setupSendingRPC235(t)
	var path string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	const workers = 12
	handles := make([]*Store, 0, workers)
	for i := 0; i < workers; i++ {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		handles = append(handles, s)
		defer s.Close()
	}
	type outcome struct {
		token *ReconciliationFence
		err   error
		index int
	}
	results := make(chan outcome, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, s := range handles {
		wg.Add(1)
		go func(index int, store *Store) {
			defer wg.Done()
			<-start
			token, err := store.AcquireReconciliationFence(ctx, "contender-912-"+string(rune('a'+index)), 30*time.Second)
			results <- outcome{token: token, err: err, index: index}
		}(i, s)
	}
	close(start)
	wg.Wait()
	close(results)
	winners := 0
	var winner outcome
	for result := range results {
		if result.err == nil {
			if result.token == nil {
				t.Fatal("nil token on successful acquisition")
			}
			winners++
			winner = result
		}
	}
	if winners != 1 {
		t.Fatalf("expected one durable fence winner, got %d", winners)
	}
	for i, s := range handles {
		if i == winner.index {
			continue
		}
		forged := *winner.token
		forged.Owner = "contender-912-" + string(rune('a'+i))
		if err := s.ReleaseReconciliationFence(ctx, forged); err == nil {
			t.Fatalf("contender %d released winner's fence", i)
		}
	}
	assertPendingWithoutProof320(t, handles[winner.index], claim)
	if err := handles[winner.index].ReleaseReconciliationFence(ctx, *winner.token); err != nil {
		t.Fatal(err)
	}
	next, err := handles[(winner.index+1)%workers].AcquireReconciliationFence(ctx, "successor-912", time.Minute)
	if err != nil {
		t.Fatalf("successor could not acquire released fence: %v", err)
	}
	if next.Generation <= winner.token.Generation {
		t.Fatalf("generation did not advance: %d <= %d", next.Generation, winner.token.Generation)
	}
	if err := handles[(winner.index+1)%workers].ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, handles[(winner.index+1)%workers], claim)
}

// TestRecovery912RenewedLeaseSurvivesReopen verifies that renewal does not
// mint a new generation and that its old token cannot outlive the handoff.
func TestRecovery912RenewedLeaseSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	seed, claim := setupSendingRPC235(t)
	var path string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := first.AcquireReconciliationFence(ctx, "renewed-912", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := first.RenewReconciliationFence(ctx, *initial, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if renewed.Generation != initial.Generation || !renewed.ExpiresAt.After(initial.ExpiresAt) {
		t.Fatal("renewal changed generation or did not extend expiry")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if _, err := second.AcquireReconciliationFence(ctx, "intruder-912", time.Second); err == nil {
		t.Fatal("renewed lease lost after reopen")
	}
	if err := second.ReleaseReconciliationFence(ctx, *renewed); err != nil {
		t.Fatal(err)
	}
	successor, err := second.AcquireReconciliationFence(ctx, "successor-912", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.ReleaseReconciliationFence(ctx, *initial); err == nil {
		t.Fatal("old generation released successor")
	}
	if err := second.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, second, claim)
}
