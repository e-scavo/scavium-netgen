package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

// Iter1863: an absent receipt must not be interpreted as permission to
// broadcast again, requeue a claim, or resolve its signed journal entry.
func TestIter1863MissingReceiptPreservesSendingJournal(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "missing-receipt-1863", 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, receiptErr: ethereum.NotFound}
	_ = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token)
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var journal, resolved, confirmations int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(resolved_at) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&journal, &resolved); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if journal != 1 || resolved != 0 || confirmations != 0 || rpc.sends != 0 {
		t.Fatalf("journal=%d resolved=%d proofs=%d sends=%d", journal, resolved, confirmations, rpc.sends)
	}
}
