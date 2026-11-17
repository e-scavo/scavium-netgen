package sqlite

import (
	"context"
	"testing"
	"time"
)

// A corrupt action must not disappear from pagination or permit a duplicate.
func TestReview921PhysicalActionIdentityCannotDisappear(t *testing.T) {
	for _, tc := range []struct{ name, update string }{
		{"review_id_blob", `UPDATE reconciliation_review_actions SET review_id=CAST(review_id AS BLOB) WHERE review_id=?`},
		{"actor_blob", `UPDATE reconciliation_review_actions SET actor=CAST(actor AS BLOB) WHERE review_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, rid, fence := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
				t.Fatal(err)
			}
			s.db.SetMaxOpenConns(1)
			if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.update, rid); err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
				t.Fatalf("hidden corruption in page: %+v", page)
			}
			if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "", fence); err == nil {
				t.Fatal("corrupt action allowed append")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout changed: %s %v", status, err)
			}
		})
	}
}

func TestReview921ChronologyCheckedBeforeActionAppend(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"review_future", `UPDATE reconciliation_reviews SET recorded_at=? WHERE id=?`},
		{"observation_future", `UPDATE reconciliation_observations SET observed_at=? WHERE id=(SELECT observation_id FROM reconciliation_reviews WHERE id=?)`},
		{"review_noncanonical", `UPDATE reconciliation_reviews SET recorded_at=? WHERE id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, rid, fence := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			ts := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339Nano)
			if tc.name == "review_noncanonical" {
				ts = time.Now().UTC().Format("2006-01-02T15:04:05+00:00")
			}
			if _, err := s.db.ExecContext(ctx, tc.query, ts, rid); err != nil {
				t.Fatal(err)
			}
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err == nil {
				t.Fatal("corrupt chronology permitted action")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("wrote action: %d %v", count, err)
			}
		})
	}
}

func TestReview921LegitimateActionHistoryRemainsAvailable(t *testing.T) {
	s, _, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "triaged", fence); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListManualReviewActions(ctx, rid, 0, 10)
	if err != nil || len(page) != 1 || page[0].Action != "acknowledged" {
		t.Fatalf("legitimate history: %+v %v", page, err)
	}
}
