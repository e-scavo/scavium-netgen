package sqlite

import (
	"context"
	"testing"
	"time"
)

// Impl26/3372-3374: an unresolved signed journal must survive process-like
// connection restarts without being silently acknowledged, deleted, or sent.
// This is an offline SQLite durability gate, not external RPC certification.
func TestRecovery3372To3374UnresolvedJournalRestart(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	initial, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(initial) != 1 {
		t.Fatalf("3372 initial journal: %d %v", len(initial), err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for cycle := 0; cycle < 3; cycle++ {
		reopened, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		attempts, err := reopened.ListUnresolvedSignedAttempts(ctx)
		if err != nil || len(attempts) != 1 {
			reopened.Close()
			t.Fatalf("3372 restart %d: %d %v", cycle, len(attempts), err)
		}
		var unresolved, all int
		if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*), SUM(CASE WHEN resolved_at IS NULL THEN 1 ELSE 0 END) FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&all, &unresolved); err != nil {
			reopened.Close()
			t.Fatal(err)
		}
		if all != 1 || unresolved != 1 {
			reopened.Close()
			t.Fatalf("3373 journal changed on restart %d: all=%d unresolved=%d", cycle, all, unresolved)
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := reopened.ListUnresolvedSignedAttempts(canceled); err == nil {
			reopened.Close()
			t.Fatal("3374 canceled read accepted")
		}
		if err := reopened.Close(); err != nil {
			t.Fatal(err)
		}
	}
	final, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer final.Close()
	fence, err := final.AcquireReconciliationFence(ctx, "restart-3374", time.Minute)
	if err != nil || fence == nil {
		t.Fatalf("3374 fence: %v", err)
	}
	attempts, err := final.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(attempts) != 1 {
		t.Fatalf("3374 journal disappeared after fence: %d %v", len(attempts), err)
	}
}

// Impl26/3375: a live reconciliation fence must not disappear merely because
// the owning process closed its SQLite connection; another owner cannot take
// over until the durable lease is explicitly expired or released.
func TestRecovery3375FenceSurvivesConnectionRestart(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "first-3375", time.Minute)
	if err != nil || fence == nil {
		t.Fatalf("initial fence: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if _, err := second.AcquireReconciliationFence(ctx, "second-3375", time.Minute); err == nil {
		t.Fatal("live fence was stolen after restart")
	}
	pending, err := second.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("journal changed during failed takeover for %s: %d %v", id, len(pending), err)
	}
	if _, err := second.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := second.AcquireReconciliationFence(ctx, "second-3375", time.Minute)
	if err != nil || successor == nil {
		t.Fatalf("expired fence could not be taken over: %v", err)
	}
	pending, err = second.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("takeover consumed unresolved journal: %d %v", len(pending), err)
	}
}
