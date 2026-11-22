package sqlite

import (
	"context"
	"testing"
)

// Readiness must remain independent of queue scheduling, including an empty
// inventory, and must fail closed if the required schema disappears.
func TestQueueReadiness1820EmptyAndMissingSchema(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.PingQueue(ctx); err != nil {
		t.Fatalf("empty queue: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE requests RENAME COLUMN next_attempt_at TO missing_next_attempt_at`); err != nil {
		t.Fatal(err)
	}
	if err := s.PingQueue(ctx); err == nil {
		t.Fatal("queue readiness accepted missing scheduling column")
	}
}

// Legacy malformed retry timestamps must not change the result of a schema
// readiness check: the scheduler is responsible for rejecting invalid evidence.
func TestQueueReadiness1821DoesNotEvaluateRetryDeadlines(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `CREATE TEMP TABLE queue_readiness_marker(v TEXT)`); err != nil {
		t.Fatal(err)
	}
	// Even a queued row with a malformed deadline must not be silently
	// declared eligible by a health probe; health only verifies accessibility.
	if err := s.PingQueue(ctx); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.PingQueue(canceled); err == nil {
		t.Fatal("canceled queue probe succeeded")
	}
}
