package sqlite

import (
	"context"
	"testing"
)

// A trigger may append a second unauthorized action while leaving the
// requested action intact. The whole audit write must roll back.
func TestReviewAction2216RejectsTriggerInjectedDuplicateAction(t *testing.T) {
	s, claim, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `CREATE TRIGGER review2216 AFTER INSERT ON reconciliation_review_actions
 BEGIN INSERT INTO reconciliation_review_actions(review_id,action,actor,note,recorded_at,fence_generation)
 VALUES(NEW.review_id,'escalated','intruder','unauthorized',NEW.recorded_at,NEW.fence_generation); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "legitimate", fence); err == nil {
		t.Fatal("accepted injected audit action")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial audit: %d %v", count, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout mutated: %s %v", status, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER review2216`); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "legitimate", fence); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("retry: %d %v", count, err)
	}
}
