package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter436: a signed journal detached from its sending reservation is not a
// clean inventory. The preflight must reject it before any RPC observation.
func TestConfirmedPreflight436DetachedUnresolvedJournalFailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE requests SET status='failed' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "detached-436", LeaseTTL: time.Second, MaxClaims: 1})
	err := cb(context.Background())
	if err == nil || !strings.Contains(err.Error(), "initial inspection") {
		t.Fatalf("detached journal accepted: %v", err)
	}
	var observations int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if observations != 0 || rpc.sends != 0 {
		t.Fatalf("detached journal caused effects: observations=%d sends=%d", observations, rpc.sends)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-detached-436", time.Second)
	if err != nil {
		t.Fatalf("preflight leaked fence: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
