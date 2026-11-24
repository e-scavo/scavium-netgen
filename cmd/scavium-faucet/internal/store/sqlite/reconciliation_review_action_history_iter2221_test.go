package sqlite

import (
	"context"
	"testing"
)

// Iter2221: a trigger modifying an earlier note preserves cardinality and
// timeline validity; the new action must not authorize that history rewrite.
func TestReviewAction2221RejectsPriorNoteMutation(t *testing.T) {
	s, _, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "original", fence); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER review2221 AFTER INSERT ON reconciliation_review_actions BEGIN UPDATE reconciliation_review_actions SET note='forged' WHERE review_id=NEW.review_id AND id<>NEW.id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "new", fence); err == nil {
		t.Fatal("prior note mutation accepted")
	}
	var count int
	var note string
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),MIN(note) FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&count, &note); err != nil || count != 1 || note != "original" {
		t.Fatalf("rollback: %d %q %v", count, note, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER review2221`); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "new", fence); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&count); err != nil || count != 2 {
		t.Fatalf("retry: %d %v", count, err)
	}
}
