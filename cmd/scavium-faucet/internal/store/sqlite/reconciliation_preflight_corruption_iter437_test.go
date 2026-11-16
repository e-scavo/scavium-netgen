package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter437: resolved history on a queued claim must never be mistaken for a
// clean startup. The historical transaction may already have paid the claim.
func TestConfirmedPreflight437QueuedResolvedHistoryFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(context.Background(), `UPDATE requests SET status='queued' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "replay-437", LeaseTTL: time.Second, MaxClaims: 1})
	err := cb(context.Background())
	if err == nil || !strings.Contains(err.Error(), "initial inspection") {
		t.Fatalf("queued replay accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "queued" || rpc.sends != 0 {
		t.Fatalf("preflight changed replay evidence: status=%s sends=%d", status, rpc.sends)
	}
}
