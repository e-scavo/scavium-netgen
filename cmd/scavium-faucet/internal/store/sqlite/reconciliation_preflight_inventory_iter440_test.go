package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter440: the operator preflight must reject a signed journal whose claim
// has been moved out of sending without touching the RPC or clearing evidence.
func TestConfirmedPreflight440DetachedJournalNoObservations(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.ExecContext(context.Background(), `UPDATE requests SET status='paused' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "inventory-440", LeaseTTL: time.Second, MaxClaims: 1})
	for i := 0; i < 2; i++ {
		err := cb(context.Background())
		if err == nil || !strings.Contains(err.Error(), "initial inspection") {
			t.Fatalf("attempt %d accepted detached journal: %v", i, err)
		}
	}
	var n int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 || rpc.sends != 0 {
		t.Fatalf("unsafe side effects: observations=%d sends=%d", n, rpc.sends)
	}
	count, err := s.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("journal lost: count=%d err=%v", count, err)
	}
}
