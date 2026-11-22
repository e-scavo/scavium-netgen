package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1851: a temporary independent writer must not force an operator to
// abandon acquisition. The next attempt rereads the durable generation.
func TestFence1851AcquireAfterTemporaryWriterContention(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(ctx, `ROLLBACK`)
	done := make(chan struct{})
	go func() {
		time.Sleep(90 * time.Millisecond)
		_, _ = conn.ExecContext(ctx, `ROLLBACK`)
		close(done)
	}()
	timeout, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	token, err := s.AcquireReconciliationFence(timeout, "retry-1851", time.Second)
	<-done
	if err != nil {
		t.Fatalf("transient writer contention rejected acquisition: %v", err)
	}
	if token.Generation != 1 {
		t.Fatalf("unexpected generation: %+v", token)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}

// Iter1852: retries must never turn a BUSY snapshot into permission to
// replace the owner that won the database lock. The loser rereads authority.
func TestFence1852ContendingSuccessorCannotBeOverwritten(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(ctx, `ROLLBACK`)
	expiry := time.Now().UTC().Add(time.Minute).Format(time.RFC3339Nano)
	if _, err := conn.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=1,owner='winner-1852',expires_at=? WHERE id=1`, expiry); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		time.Sleep(80 * time.Millisecond)
		_, e := conn.ExecContext(ctx, `COMMIT`)
		done <- e
	}()
	timeout, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	loser, acquireErr := s.AcquireReconciliationFence(timeout, "loser-1852", time.Minute)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if acquireErr == nil || loser != nil {
		t.Fatalf("replaced live successor: %+v %v", loser, acquireErr)
	}
	var generation int64
	var owner string
	if err := s.db.QueryRowContext(ctx, `SELECT generation,owner FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner); err != nil {
		t.Fatal(err)
	}
	if generation != 1 || owner != "winner-1852" {
		t.Fatalf("lost winner authority: generation=%d owner=%q", generation, owner)
	}
}

// Iter1853: the retry budget is bounded by the caller's context; an aborted
// operator must not acquire a lease after the blocking writer goes away.
func TestFence1853CancelledContenderNeverAcquires(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	timeout, cancel := context.WithTimeout(ctx, 60*time.Millisecond)
	defer cancel()
	token, acquireErr := s.AcquireReconciliationFence(timeout, "cancelled-1853", time.Minute)
	if token != nil || acquireErr == nil {
		t.Fatalf("cancelled contender acquired: %+v %v", token, acquireErr)
	}
	if _, err := conn.ExecContext(ctx, `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	var generation int64
	var owner string
	if err := s.db.QueryRowContext(ctx, `SELECT generation,owner FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner); err != nil {
		t.Fatal(err)
	}
	if generation != 0 || owner != "" {
		t.Fatalf("cancelled contender changed authority: generation=%d owner=%q", generation, owner)
	}
}
