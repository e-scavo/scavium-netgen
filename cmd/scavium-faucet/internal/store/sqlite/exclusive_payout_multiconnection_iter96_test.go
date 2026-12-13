package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Independent Store handles use separate SQLite connection pools and the same
// on-disk database. This exercises the cross-process locking contract rather
// than sharing a *sql.DB as the earlier regression test did.
func TestExclusivePayoutIndependentConnectionsIter96(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "shared.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, id := range []string{"cross_a_96", "cross_b_96", "cross_c_96"} {
		claim := testClaim(id)
		claim.Status = domain.ClaimStatusQueued
		if _, err := first.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
	}
	stores := []*Store{first, second}
	type result struct {
		ids []string
		err error
	}
	results := make(chan result, len(stores))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, store := range stores {
		wg.Add(1)
		go func(s *Store) {
			defer wg.Done()
			<-start
			claims, err := s.DequeueOneForPayout(ctx)
			r := result{err: err}
			for _, c := range claims {
				r.ids = append(r.ids, c.ID)
			}
			results <- r
		}(store)
	}
	close(start)
	wg.Wait()
	close(results)
	reserved := 0
	for r := range results {
		if r.err != nil {
			t.Fatalf("independent reservation: %v", r.err)
		}
		reserved += len(r.ids)
	}
	if reserved != 1 {
		t.Fatalf("two independent connections reserved %d claims; want exactly one", reserved)
	}
	var sending int
	if err := second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil {
		t.Fatal(err)
	}
	if sending != 1 {
		t.Fatalf("durable sending claims=%d, want one", sending)
	}
	// Reopening the database cannot silently release an in-flight claim.
	third, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	claims, err := third.DequeueOneForPayout(ctx)
	if err != nil || len(claims) != 0 {
		t.Fatalf("reopened store bypassed reservation: %v %v", claims, err)
	}
}

func TestExclusivePayoutMissingJournalFailsClosedIter96(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("missing_journal_96")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TABLE signed_transaction_attempts`); err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(claims) != 0 {
		t.Fatalf("missing journal must fail closed: %v %v", claims, err)
	}
	stored, err := s.GetClaim(ctx, claim.ID)
	if err != nil || stored.Status != domain.ClaimStatusQueued {
		t.Fatalf("claim mutated on journal error: %v %v", stored, err)
	}
	if errors.Is(err, context.Canceled) {
		t.Fatal("unexpected context cancellation")
	}
}
