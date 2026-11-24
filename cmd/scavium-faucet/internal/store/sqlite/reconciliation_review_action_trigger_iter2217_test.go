package sqlite

import (
	"context"
	"testing"
)

// An existing historical action must remain intact when a later write is
// rejected because a trigger appended another apparently valid event.
func TestReviewAction2217PreservesExistingHistoryOnInjectedAction(t *testing.T) {
	s, claim, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "first", fence); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `CREATE TRIGGER review2217 AFTER INSERT ON reconciliation_review_actions
 BEGIN INSERT INTO reconciliation_review_actions(review_id,action,actor,note,recorded_at,fence_generation)
 VALUES(NEW.review_id,'acknowledged','intruder','unauthorized',NEW.recorded_at,NEW.fence_generation); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "second", fence); err == nil {
		t.Fatal("accepted injected action")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&count); err != nil || count != 1 {
		t.Fatalf("history changed: %d %v", count, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout changed: %q %v", status, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER review2217`); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "second", fence); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&count); err != nil || count != 2 {
		t.Fatalf("retry count: %d %v", count, err)
	}
}
