package sqlite

import (
	"context"
	"strings"
	"testing"
)

// A review with zero actions still represents historical evidence; its parent
// must be checked even when a cursor returns no rows.
func TestReview923EmptyHistoryParentCorruption(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"hash", `UPDATE reconciliation_reviews SET tx_hash='0xinvalid' WHERE id=?`},
		{"decision", `UPDATE reconciliation_reviews SET decision='unknown' WHERE id=?`},
		{"observation_date", `UPDATE reconciliation_observations SET observed_at='2026-01-01T00:00:00+00:00' WHERE id=(SELECT observation_id FROM reconciliation_reviews WHERE id=?)`},
		{"review_date", `UPDATE reconciliation_reviews SET recorded_at='2026-01-01T00:00:00+00:00' WHERE id=?`},
		{"observation_hash_blob", `UPDATE reconciliation_observations SET tx_hash=CAST(tx_hash AS BLOB) WHERE id=(SELECT observation_id FROM reconciliation_reviews WHERE id=?)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, rid, fence := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, tc.sql, rid); err != nil {
				// The schema itself prevents an invalid decision. In this
				// case no corrupted parent can be constructed through SQL.
				if tc.name == "decision" {
					if !strings.Contains(err.Error(), "CHECK constraint") {
						t.Fatalf("unexpected decision rejection: %v", err)
					}
					return
				}
				t.Fatal(err)
			}
			for _, cursor := range []int64{0, 1000000} {
				if actions, err := s.ListManualReviewActions(ctx, rid, cursor, 10); err == nil {
					t.Fatalf("corrupt parent accepted with cursor %d: %+v", cursor, actions)
				}
			}
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err == nil {
				t.Fatal("appended action to corrupt parent")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&count); err != nil || count != 0 {
				t.Fatalf("actions changed: %d %v", count, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout changed: %q %v", status, err)
			}
		})
	}
}

func TestReview923EmptyHistoryValidParentAndLaterAction(t *testing.T) {
	s, _, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	for _, cursor := range []int64{0, 999999} {
		actions, err := s.ListManualReviewActions(ctx, rid, cursor, 10)
		if err != nil || len(actions) != 0 {
			t.Fatalf("valid empty page %d: %+v %v", cursor, actions, err)
		}
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
		t.Fatal(err)
	}
	actions, err := s.ListManualReviewActions(ctx, rid, 0, 10)
	if err != nil || len(actions) != 1 {
		t.Fatalf("valid action: %+v %v", actions, err)
	}
	// Recheck after a short elapsed time: historical evidence remains readable.
}
