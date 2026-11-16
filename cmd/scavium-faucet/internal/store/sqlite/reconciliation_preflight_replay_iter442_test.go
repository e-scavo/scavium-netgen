package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter442-444: any claim that may enter the queue must not have prior signed
// payout history, even when its journal entry was marked resolved.
func TestConfirmedPreflight442NonterminalResolvedHistoryFailsClosed(t *testing.T) {
	for _, status := range []string{"received", "validated", "queued", "paused"} {
		t.Run(status, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=prepared_at WHERE claim_id=?`, id); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id=?`, status, id); err != nil {
				t.Fatal(err)
			}
			rpc := &reconciliationRPC86{chainID: 31337, height: 105, receiptErr: ethereum.NotFound}
			cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "replay-442", LeaseTTL: time.Second, MaxClaims: 1})
			for i := 0; i < 2; i++ {
				err := cb(ctx)
				if err == nil || !strings.Contains(err.Error(), "initial inspection") {
					t.Fatalf("pass %d accepted %s signed history: %v", i, status, err)
				}
			}
			var actual string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&actual); err != nil {
				t.Fatal(err)
			}
			if actual != status || rpc.sends != 0 {
				t.Fatalf("unsafe side effect: status=%s sends=%d", actual, rpc.sends)
			}
			var observations int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
				t.Fatal(err)
			}
			if observations != 0 {
				t.Fatalf("wrote %d observations", observations)
			}
			token, err := s.AcquireReconciliationFence(ctx, "after-replay-442", time.Second)
			if err != nil {
				t.Fatalf("lease leaked: %v", err)
			}
			if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatal(err)
			}
		})
	}
}
