package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Simulate an out-of-band SQLite writer that bypasses foreign-key enforcement.
// The production read path must detect the resulting durable corruption.
func review919CorruptIdentity(t *testing.T, s *Store, id int64) {
	t.Helper()
	s.db.SetMaxOpenConns(1)
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET claim_id=CAST(claim_id AS BLOB) WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA foreign_keys=ON`); err != nil {
		t.Fatal(err)
	}
}

// A later observation whose claim identity is stored as BLOB must not be
// invisible to the review authority check (TEXT equality alone misses it).
func TestReview919BlobSupersedingObservationBlocksReview(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "review-919", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *f); err != nil {
		t.Fatal(err)
	}
	var old int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *f); err != nil {
		t.Fatal(err)
	}
	var newer int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&newer); err != nil {
		t.Fatal(err)
	}
	if newer <= old {
		t.Fatal("second observation missing")
	}
	review919CorruptIdentity(t, s, newer)
	if err = s.MarkSendingForManualReview(ctx, old, *f); err == nil {
		t.Fatal("accepted review despite corrupted newer observation")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_reviews`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("review mutated: %d %v", n, err)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout mutated: %q %v", status, err)
	}
}

func TestReview919BlobSupersedingObservationBlocksInventory(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "inventory-919", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *f); err != nil {
		t.Fatal(err)
	}
	var old int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, old, *f); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *f); err != nil {
		t.Fatal(err)
	}
	var newer int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&newer); err != nil {
		t.Fatal(err)
	}
	if newer <= old {
		t.Fatal("second observation missing")
	}
	review919CorruptIdentity(t, s, newer)
	if page, err := s.ListManualReviews(ctx, 0, 10); err == nil {
		t.Fatalf("corrupted observation hidden from inventory: %+v", page)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("payout mutated: %q %v", status, err)
	}
}

func TestReview919NormalSupersessionPreservesHistoricalInventory(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	f, err := s.AcquireReconciliationFence(ctx, "control-919", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *f); err != nil {
		t.Fatal(err)
	}
	var old int64
	if err = s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkSendingForManualReview(ctx, old, *f); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *f); err != nil {
		t.Fatal(err)
	}
	page, err := s.ListManualReviews(ctx, 0, 10)
	if err != nil || len(page) != 1 || page[0].EvidenceCurrent || !page[0].JournalUnresolved {
		t.Fatalf("historical review not preserved as stale: %+v %v", page, err)
	}
}
