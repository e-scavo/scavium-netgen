package sqlite

import (
	"context"
	"testing"
	"time"
)

// A durable operator identity must not contain invisible separators or format
// characters: it is audit evidence, not free-form display text.
func TestReview920ActorInputAndStoredCorruption(t *testing.T) {
	s, claim, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	for _, actor := range []string{"operator\u200badmin", "operator\u00a0admin", "operator\nadmin", string([]byte{0xff, 'a'})} {
		if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", actor, "", fence); err == nil {
			t.Fatalf("accepted invalid actor %q", actor)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid actor wrote audit history: %d %v", count, err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_review_actions SET actor=? WHERE review_id=?`, "operator\u200badmin", rid); err != nil {
		t.Fatal(err)
	}
	if page, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
		t.Fatalf("accepted corrupt actor: %+v", page)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout mutated: %q %v", status, err)
	}
}

func TestReview920ActionParentPhysicalIdentity(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"observation_claim", `UPDATE reconciliation_observations SET claim_id=CAST(claim_id AS BLOB) WHERE id=(SELECT observation_id FROM reconciliation_reviews WHERE id=?)`},
		{"observation_hash", `UPDATE reconciliation_observations SET tx_hash=CAST(tx_hash AS BLOB) WHERE id=(SELECT observation_id FROM reconciliation_reviews WHERE id=?)`},
		{"review_claim", `UPDATE reconciliation_reviews SET claim_id=CAST(claim_id AS BLOB) WHERE id=?`},
		{"review_hash", `UPDATE reconciliation_reviews SET tx_hash=CAST(tx_hash AS BLOB) WHERE id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, rid, fence := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
				t.Fatal(err)
			}
			// SQLite affinity may normalize some writes; CAST(... AS BLOB) forces the physical type.
			s.db.SetMaxOpenConns(1)
			if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.query, rid); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=ON`); err != nil {
				t.Fatal(err)
			}
			if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "", fence); err == nil {
				t.Fatal("corrupt parent authorized action")
			}
			if page, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
				t.Fatalf("corrupt parent displayed: %+v", page)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_review_actions WHERE review_id=?`, rid).Scan(&count); err != nil || count != 1 {
				t.Fatalf("actions mutated: %d %v", count, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout mutated: %q %v", status, err)
			}
		})
	}
}

func TestReview920NoncanonicalHistoricalDates(t *testing.T) {
	for _, tc := range []struct{ name, table, column string }{
		{"action", "reconciliation_review_actions", "recorded_at"},
		{"review", "reconciliation_reviews", "recorded_at"},
		{"observation", "reconciliation_observations", "observed_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, rid, fence := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
				t.Fatal(err)
			}
			// Alternate UTC encoding parses but is never written by this store.
			ts := time.Now().UTC().Add(-time.Second).Format("2006-01-02T15:04:05+00:00")
			var query string
			switch tc.table {
			case "reconciliation_review_actions":
				query = `UPDATE reconciliation_review_actions SET recorded_at=? WHERE review_id=?`
			case "reconciliation_reviews":
				query = `UPDATE reconciliation_reviews SET recorded_at=? WHERE id=?`
			default:
				query = `UPDATE reconciliation_observations SET observed_at=? WHERE id=(SELECT observation_id FROM reconciliation_reviews WHERE id=?)`
			}
			if _, err := s.db.ExecContext(ctx, query, ts, rid); err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListManualReviewActions(ctx, rid, 0, 10); tc.table != "reconciliation_observations" && err == nil {
				t.Fatalf("accepted noncanonical action/parent date: %+v", page)
			}
			if page, err := s.ListManualReviews(ctx, 0, 10); tc.table != "reconciliation_review_actions" && err == nil {
				t.Fatalf("accepted noncanonical review evidence date: %+v", page)
			}
		})
	}
}
