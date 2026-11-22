package sqlite

import (
	"context"
	"testing"
	"time"
)

// A predecessor may expire while a new acquisition is waiting for SQLite's
// write lock. The decision must use the clock after the wait, not before it.
func TestFence1847AcquireAfterWriterWaitUsesFreshClock(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	prior, err := s.AcquireReconciliationFence(ctx, "prior-1847", 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s.db.SetMaxOpenConns(1)
	if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	locked := true
	defer func() {
		if locked {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	type result struct {
		token *ReconciliationFence
		err   error
	}
	done := make(chan result, 1)
	go func() {
		token, e := s.AcquireReconciliationFence(ctx, "successor-1847", time.Minute)
		done <- result{token, e}
	}()
	time.Sleep(350 * time.Millisecond)
	if _, err = conn.ExecContext(ctx, "COMMIT"); err != nil {
		t.Fatal(err)
	}
	locked = false
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("expired predecessor rejected after lock wait: %v", r.err)
		}
		if r.token.Generation != prior.Generation+1 {
			t.Fatalf("generation: got %d want %d", r.token.Generation, prior.Generation+1)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("acquisition blocked after writer released")
	}
}
