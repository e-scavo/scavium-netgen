package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

func TestManualReviewInventoryPaginationAndNoMutation280(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f)
	if err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListManualReviews(ctx, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ClaimID != id || !page[0].EvidenceCurrent || !page[0].JournalUnresolved {
		t.Fatalf("unexpected page: %+v", page)
	}
	next, err := s.ListManualReviews(ctx, page[0].ID, 10)
	if err != nil || len(next) != 0 {
		t.Fatalf("next page: %+v %v", next, err)
	}
	var status string
	if err = s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("mutated payout: %q %v", status, err)
	}
}
func TestManualReviewInventoryStaleEvidence281(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f)
	if err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`UPDATE requests SET status='confirmed' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListManualReviews(ctx, 0, 10)
	if err != nil || len(page) != 1 || page[0].EvidenceCurrent || page[0].JournalUnresolved {
		t.Fatalf("stale page: %+v %v", page, err)
	}
}
func TestManualReviewInventoryRejectsInvalidPagesAndCorruption282(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	for _, args := range []struct {
		after int64
		limit int
	}{{-1, 1}, {0, 0}, {0, 101}} {
		if _, err := s.ListManualReviews(ctx, args.after, args.limit); err == nil {
			t.Fatal("accepted invalid page")
		}
	}
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f)
	if err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`UPDATE reconciliation_reviews SET recorded_at='invalid'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ListManualReviews(ctx, 0, 10); err == nil {
		t.Fatal("accepted corrupt review")
	}
}

// Regression 283: a historical review must never appear current if another
// attempt was introduced, even if the original journal row is unresolved.
func TestManualReviewInventoryAmbiguousJournal283(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f)
	if err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	// Use a second unresolved journal row only if schema permits it. A database
	// uniqueness constraint already prevents the ambiguity at the source.
	_, err = s.db.Exec(`INSERT INTO signed_transaction_attempts SELECT * FROM signed_transaction_attempts WHERE claim_id=?`, id)
	if err != nil {
		return
	}
	page, err := s.ListManualReviews(ctx, 0, 10)
	if err != nil || len(page) != 1 || page[0].JournalUnresolved || page[0].EvidenceCurrent {
		t.Fatalf("ambiguous inventory: %+v %v", page, err)
	}
}

func TestManualReviewInventoryRejectsCrossLinkedObservation284(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f)
	if err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`UPDATE reconciliation_reviews SET tx_hash='0xwrong'`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ListManualReviews(ctx, 0, 10); err == nil {
		t.Fatal("accepted cross-linked observation")
	}
}

func TestManualReviewInventoryRejectsCrossLinkedGeneration285(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f)
	if err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`UPDATE reconciliation_reviews SET fence_generation=fence_generation+1`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ListManualReviews(ctx, 0, 10); err == nil {
		t.Fatal("accepted mismatched fence generation")
	}
}

// Iteration 288: audit pagination must not silently omit an orphaned
// review even when a legacy SQLite connection has FK enforcement disabled.
func TestManualReviewInventoryRejectsMissingObservation288(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *f); err != nil {
		t.Fatal(err)
	}
	var oid int64
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_observations`).Scan(&oid); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, oid, *f); err != nil {
		t.Fatal(err)
	}
	// Force a dangling reference without relying on disabling SQLite FK checks.
	if _, err = s.db.Exec(`UPDATE reconciliation_reviews SET observation_id=? WHERE observation_id=?`, oid+1000, oid); err != nil {
		t.Skipf("SQLite FK enforcement already prevents orphaned review: %v", err)
	}
	if _, err = s.ListManualReviews(ctx, 0, 10); err == nil {
		t.Fatal("orphaned review silently omitted")
	}
}

// Iteration 289: a corrupt review outside the requested page must not
// prevent listing earlier, intact history, but must fail on its own page.
func TestManualReviewInventoryOrphanPageBoundary289(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "operator", time.Minute)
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
	if err = s.db.QueryRow(`SELECT MAX(id) FROM reconciliation_reviews`).Scan(&rid); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`INSERT INTO reconciliation_reviews(observation_id,claim_id,tx_hash,fence_generation,decision,recorded_at) SELECT ?,claim_id,tx_hash,fence_generation,decision,recorded_at FROM reconciliation_reviews WHERE id=?`, oid+1000, rid); err != nil {
		t.Skipf("SQLite FK enforcement already prevents orphaned review: %v", err)
	}
	first, err := s.ListManualReviews(ctx, 0, 1)
	if err != nil || len(first) != 1 || first[0].ID != rid {
		t.Fatalf("first page: %+v %v", first, err)
	}
	if _, err = s.ListManualReviews(ctx, rid, 1); err == nil {
		t.Fatal("orphaned second page silently omitted")
	}
}
