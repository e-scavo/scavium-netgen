package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

func setupManualReviewAction291(t *testing.T) (*Store, string, int64, ReconciliationFence) {
	t.Helper()
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "triage", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f); err != nil {
		t.Fatal(err)
	}
	var oid, rid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow(`SELECT id FROM reconciliation_reviews WHERE observation_id=?`, oid).Scan(&rid); err != nil {
		t.Fatal(err)
	}
	return s, id, rid, *f
}
func TestManualReviewActionLifecycle291(t *testing.T) {
	s, id, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "investigating", f); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "escalated", "operator", "needs chain review", f); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "duplicate", f); err == nil {
		t.Fatal("duplicate accepted")
	}
	page, err := s.ListManualReviewActions(ctx, rid, 0, 1)
	if err != nil || len(page) != 1 || page[0].Action != "acknowledged" {
		t.Fatalf("page: %+v %v", page, err)
	}
	next, err := s.ListManualReviewActions(ctx, rid, page[0].ID, 10)
	if err != nil || len(next) != 1 || next[0].Action != "escalated" {
		t.Fatalf("next: %+v %v", next, err)
	}
	var status string
	if err = s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout mutated: %q %v", status, err)
	}
}
func TestManualReviewActionRejectsRevokedFence292(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.ReleaseReconciliationFence(ctx, f); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err == nil {
		t.Fatal("stale fence accepted")
	}
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_review_actions`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("actions: %d %v", count, err)
	}
}
func TestManualReviewActionValidation293(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct{ action, actor, note string }{{"bad", "operator", ""}, {"acknowledged", "", ""}, {"acknowledged", " operator", ""}} {
		if err := s.RecordManualReviewAction(ctx, rid, tc.action, tc.actor, tc.note, f); err == nil {
			t.Fatalf("accepted invalid %+v", tc)
		}
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 101); err == nil {
		t.Fatal("invalid limit accepted")
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE reconciliation_review_actions SET recorded_at='broken'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
		t.Fatal("corrupt date accepted")
	}
}

// Regression: a historical action must not silently survive an externally
// corrupted review/observation association.
func TestManualReviewActionHistoryRejectsMismatchedObservation295(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "investigating", f); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE reconciliation_reviews SET tx_hash='0xcorrupt' WHERE id=?`, rid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
		t.Fatal("mismatched review evidence accepted")
	}
}

func TestManualReviewActionHistoryRejectsInvalidActor296(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE reconciliation_review_actions SET actor=' operator' WHERE review_id=?`, rid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
		t.Fatal("invalid actor accepted")
	}
}

func TestManualReviewActionHistoryRejectsMissingObservation297(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err != nil {
		t.Fatal(err)
	}
	// SQLite foreign keys may prohibit this corruption; in that case the
	// integrity invariant is already enforced by the database.
	if _, err := s.db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		t.Skipf("cannot disable foreign keys: %v", err)
	}
	var oid int64
	if err := s.db.QueryRow(`SELECT observation_id FROM reconciliation_reviews WHERE id=?`, rid).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DELETE FROM reconciliation_observations WHERE id=?`, oid); err != nil {
		t.Skipf("database prevents orphan: %v", err)
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
		t.Fatal("missing observation accepted")
	}
}

// Iteration 299: the storage layer must enforce uniqueness even when a second
// writer bypasses RecordManualReviewAction.
func TestManualReviewActionUniqueAtDatabase299(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.Exec(`INSERT INTO reconciliation_review_actions(review_id,action,actor,note,recorded_at,fence_generation) VALUES(?,?,?,?,?,?)`, rid, "acknowledged", "external", "", time.Now().UTC().Format(time.RFC3339Nano), f.Generation)
	if err == nil {
		t.Fatal("database accepted duplicate action")
	}
}

// Iteration 300: historical action chronology cannot precede its parent review.
func TestManualReviewActionHistoryRejectsPredatingParent300(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE reconciliation_review_actions SET recorded_at='2000-01-01T00:00:00Z' WHERE review_id=?`, rid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
		t.Fatal("accepted action predating review")
	}
}

// Iteration 301: an action must not claim an older fencing generation than
// the generation that originally produced the reviewed evidence.
func TestManualReviewActionHistoryRejectsOlderGeneration301(t *testing.T) {
	s, _, rid, f := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", f); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE reconciliation_review_actions SET fence_generation=0 WHERE review_id=?`, rid); err == nil {
		t.Fatal("database accepted invalid generation")
	}
	if _, err := s.db.Exec(`UPDATE reconciliation_reviews SET fence_generation=fence_generation+1 WHERE id=?`, rid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListManualReviewActions(ctx, rid, 0, 10); err == nil {
		t.Fatal("accepted mismatched parent generation")
	}
}
