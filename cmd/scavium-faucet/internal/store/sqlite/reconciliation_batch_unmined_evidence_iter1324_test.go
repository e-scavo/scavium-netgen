package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// An absent receipt remains a durable, correctly bound observation. It must
// never resolve a payout or cause a broadcast, even after the stricter batch
// identity validation is applied.
func TestBatchUnminedObservationBoundAndUnresolved1324(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-unmined-1324", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || summary.Inspected != 1 || summary.Unresolved != 1 || summary.Resolved != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var observedHash, expectedHash, status string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observedHash); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&expectedHash); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if observedHash != expectedHash || status != "sending" || rpc.sends != 0 {
		t.Fatalf("hash=%q expected=%q status=%q broadcasts=%d", observedHash, expectedHash, status, rpc.sends)
	}
}
