package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter338: an orphan sending reservation must not be silently skipped by the
// signed-journal enumeration; no RPC or durable observation is permitted.
func TestFencedBatchRejectsOrphanSending338(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("batch-orphan-338")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "batch-orphan-338", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 2)
	if err == nil || summary.Inspected != 0 || summary.Resolved != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("observations=%d err=%v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

// Iter339: even a journal with no unresolved rows cannot hide a sending claim.
func TestFencedBatchRejectsMissingJournal339(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	// Build a genuine orphan sending reservation rather than deleting a
	// versioned journal, which is intentionally immutable in production.
	c := testClaim("batch-missing-339")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "batch-missing-339", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err == nil || summary.Inspected != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
