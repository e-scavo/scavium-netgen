package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter335: batch must not override the existing exclusive sending reservation
// contract. Reject before RPC or durable observation when the database has
// multiple active sending claims (including legacy/out-of-band corruption).
func TestFencedBatchRejectsMultipleSending335(t *testing.T) {
	s, first := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("batch-exclusive-335")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "batch-exclusive-335", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 2)
	if err == nil || summary.Inspected != 0 || summary.Resolved != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var observations int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&observations); err != nil || observations != 0 {
		t.Fatalf("observations=%d err=%v", observations, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	for _, id := range []string{first, claim.ID} {
		var status string
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
			t.Fatalf("claim=%s status=%s err=%v", id, status, err)
		}
	}
}
