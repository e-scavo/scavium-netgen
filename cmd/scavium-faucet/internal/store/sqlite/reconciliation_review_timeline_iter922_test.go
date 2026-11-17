package sqlite

import (
	"context"
	"testing"
	"time"
)

// A valid page cursor must never conceal an earlier corrupt audit action.
func TestReview922HistoricalCorruptionCannotHideBehindCursor(t *testing.T) {
	for _, tc := range []struct {
		name, update string
		arg          any
	}{
		{"future", `UPDATE reconciliation_review_actions SET recorded_at=? WHERE review_id=?`, time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339Nano)},
		{"noncanonical", `UPDATE reconciliation_review_actions SET recorded_at=? WHERE review_id=?`, "2026-01-01T00:00:00+00:00"},
		{"unicode_actor", `UPDATE reconciliation_review_actions SET actor=? WHERE review_id=?`, "oper\u200bator"},
		{"before_parent", `UPDATE reconciliation_review_actions SET recorded_at=? WHERE review_id=?`, "2000-01-01T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, rid, fence := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
				t.Fatal(err)
			}
			var id int64
			if err := s.db.QueryRowContext(ctx, `SELECT id FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&id); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.update, tc.arg, rid); err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListManualReviewActions(ctx, rid, id, 10); err == nil {
				t.Fatalf("corrupt earlier action hidden by cursor: %+v", page)
			}
			if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "", fence); err == nil {
				t.Fatal("appended to corrupt action history")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout mutated: %q %v", status, err)
			}
		})
	}
}

func TestReview922LegitimatePaginationAndAppend(t *testing.T) {
	s, _, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "", fence); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListManualReviewActions(ctx, rid, 0, 1)
	if err != nil || len(page) != 1 {
		t.Fatalf("first page %+v %v", page, err)
	}
	next, err := s.ListManualReviewActions(ctx, rid, page[0].ID, 1)
	if err != nil || len(next) != 1 || next[0].ID <= page[0].ID {
		t.Fatalf("next page %+v %v", next, err)
	}
	empty, err := s.ListManualReviewActions(ctx, rid, next[0].ID, 1)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty page %+v %v", empty, err)
	}
}

func TestReview922GenerationRegressionOutsidePageRejected(t *testing.T) {
	s, _, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	for _, action := range []string{"acknowledged", "escalated"} {
		if err := s.RecordManualReviewAction(ctx, rid, action, "operator", "", fence); err != nil {
			t.Fatal(err)
		}
	}
	var firstID, secondID int64
	if err := s.db.QueryRowContext(ctx, `SELECT MIN(id),MAX(id) FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&firstID, &secondID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_review_actions SET fence_generation=fence_generation+10 WHERE id=?`, firstID); err != nil {
		t.Fatal(err)
	}
	if page, err := s.ListManualReviewActions(ctx, rid, secondID, 10); err == nil {
		t.Fatalf("generation regression hidden by cursor: %+v", page)
	}
}
