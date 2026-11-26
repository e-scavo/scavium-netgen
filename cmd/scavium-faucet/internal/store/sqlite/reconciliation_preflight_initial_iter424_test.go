package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// A corrupt durable journal must be detected before the fenced batch writes
// any new on-chain observation, not merely during the final inspection.
func TestConfirmedPreflight424RejectsCorruptJournalBeforeReconcile(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE signed_transaction_attempts SET prepared_at='not-a-timestamp' WHERE claim_id=?`, id); err == nil {
		t.Fatal("journal timestamp corruption bypassed immutable journal fence")
	}
	var before int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&before); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	callback := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "preflight-initial-424", LeaseTTL: time.Second, MaxClaims: 1})
	err := callback(context.Background())
	if err != nil && strings.Contains(err.Error(), "initial inspection") {
		t.Fatalf("rejected journal mutation poisoned initial inventory: %v", err)
	}
	var after int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before+1 {
		t.Fatalf("valid immutable journal did not follow normal preflight observation path: before=%d after=%d", before, after)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight must not broadcast")
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-initial-424", time.Second)
	if err != nil {
		t.Fatalf("initial failure did not release fence: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
