package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// A review cannot be created from a noncanonical observation timestamp,
// even if time.Parse accepts the alternative UTC spelling.
func TestReview924RejectsNoncanonicalObservationBeforeInsert(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "review-924", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, claim, 2, *fence); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET observed_at=? WHERE id=?`, time.Now().UTC().Add(-time.Second).Format("2006-01-02T15:04:05+00:00"), id); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, id, *fence); err == nil {
		t.Fatal("noncanonical observation authorized review")
	}
	var reviews int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&reviews); err != nil || reviews != 0 {
		t.Fatalf("review inserted: %d %v", reviews, err)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout changed: %s %v", status, err)
	}
}

func TestReview924RejectsInvalidStoredObservationOwner(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "review-924-owner", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, claim, 2, *fence); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET fence_owner=? WHERE id=?`, "review-924-owner\u200b", id); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, id, *fence); err == nil {
		t.Fatal("invalid owner authorized review")
	}
}

func TestReview924InventoryRejectsSignedJournalPhysicalCorruption(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"hash_blob", `UPDATE signed_transaction_attempts SET tx_hash=CAST(tx_hash AS BLOB) WHERE claim_id=?`},
		{"claim_blob", `UPDATE signed_transaction_attempts SET claim_id=CAST(claim_id AS BLOB) WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, _, _ := setupManualReviewAction291(t)
			defer s.Close()
			ctx := context.Background()
			s.db.SetMaxOpenConns(1)
			if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.sql, claim); err == nil {
				t.Fatal("immutable signed journal accepted physical type mutation")
			}
			if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=ON`); err != nil {
				t.Fatal(err)
			}
			if page, err := s.ListManualReviews(ctx, 0, 10); err != nil || len(page) != 1 {
				t.Fatalf("rejected mutation damaged valid review inventory: %+v %v", page, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("payout changed: %q %v", status, err)
			}
		})
	}
}

func TestReview924ValidInventoryPreserved(t *testing.T) {
	s, _, rid, fence := setupManualReviewAction291(t)
	defer s.Close()
	ctx := context.Background()
	page, err := s.ListManualReviews(ctx, 0, 10)
	if err != nil || len(page) != 1 || page[0].ID != rid || !page[0].JournalUnresolved {
		t.Fatalf("valid inventory: %+v %v", page, err)
	}
	if err := s.RecordManualReviewAction(ctx, rid, "acknowledged", "operator", "", fence); err != nil {
		t.Fatal(err)
	}
	actions, err := s.ListManualReviewActions(ctx, rid, 0, 10)
	if err != nil || len(actions) != 1 {
		t.Fatalf("valid action: %+v %v", actions, err)
	}
}
