package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter457: a resolved journal must not make a received/queued claim safe to enqueue.
func TestReplayQueueBarrier457Enqueue(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"received", "queued"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id=?`, status, id); err != nil {
			t.Fatal(err)
		}
		if err := s.Enqueue(ctx, id); err == nil || !strings.Contains(err.Error(), "signed payout history") {
			t.Fatalf("enqueue status %s accepted signed history: %v", status, err)
		}
		var got string
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != status {
			t.Fatalf("enqueue changed %s to %s", status, got)
		}
	}
}

// Iter458: repair must not turn a previously signed payout into new queue work.
func TestReplayQueueBarrier458RecoverReceived(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='received' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	n, err := s.RecoverReceivedClaims(ctx, 10)
	if n != 0 || err == nil || !strings.Contains(err.Error(), "signed payout history") {
		t.Fatalf("recovery accepted replay: %d %v", n, err)
	}
	var got string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "received" {
		t.Fatalf("recovery changed status to %s", got)
	}
}

// Iter459: legacy DequeueBatch is protected even without worker preflight.
func TestReplayQueueBarrier459Dequeue(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='queued' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if len(claims) != 0 || err == nil || !strings.Contains(err.Error(), "signed payout history") {
		t.Fatalf("dequeue accepted replay: %d %v", len(claims), err)
	}
	var got string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "queued" {
		t.Fatalf("dequeue changed status to %s", got)
	}
}
