package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2315-2317: after durable signed preparation, a fresh operator connection
// must distinguish an unknown receipt, an immature receipt and an orphaned
// receipt. None is permission to resend or resolve. A subsequently stable
// canonical receipt must be committed exactly once, without RPC broadcasting.
func TestRecovery2315To2317RestartAmbiguousRPCMatrix(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*reconciliationRPC86)
	}{
		{"2315-missing-receipt", func(r *reconciliationRPC86) { r.receipt = nil; r.receiptErr = ethereum.NotFound }},
		{"2316-insufficient-finality", func(r *reconciliationRPC86) { r.height = 100 }},
		{"2317-orphaned-block", func(r *reconciliationRPC86) {
			r.header = &types.Header{Number: big.NewInt(100), Extra: []byte("orphan-2317")}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seed, claim := setupSendingRPC235(t)
			ctx := context.Background()
			var path string
			if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			if err := seed.Close(); err != nil {
				t.Fatal(err)
			}
			restarted, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer restarted.Close()
			fence, err := restarted.AcquireReconciliationFence(ctx, "restart-rpc-2315", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			stable, err := recovery815RPC(restarted, claim)
			if err != nil {
				t.Fatal(err)
			}
			ambiguous, err := recovery815RPC(restarted, claim)
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(ambiguous)
			if err := restarted.InspectRecordAndResolveConfirmedFenced(ctx, ambiguous, claim, 3, *fence); err == nil {
				t.Fatal("ambiguous RPC authorized confirmation")
			}
			assertPendingWithoutProof320(t, restarted, claim)
			if ambiguous.sends != 0 {
				t.Fatal("ambiguous recovery rebroadcast payout")
			}
			if err := restarted.InspectRecordAndResolveConfirmedFenced(ctx, stable, claim, 3, *fence); err != nil {
				t.Fatalf("stable canonical retry: %v", err)
			}
			if stable.sends != 0 {
				t.Fatal("canonical recovery rebroadcast payout")
			}
			var proofs, txs, unresolved int
			if err := restarted.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := restarted.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&txs); err != nil {
				t.Fatal(err)
			}
			if err := restarted.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if proofs != 1 || txs != 1 || unresolved != 0 {
				t.Fatalf("incomplete/duplicate canonical resolution: proofs=%d txs=%d unresolved=%d", proofs, txs, unresolved)
			}
			if err := restarted.InspectRecordAndResolveConfirmedFenced(ctx, stable, claim, 3, *fence); err == nil {
				t.Fatal("duplicate canonical resolution accepted")
			}
		})
	}
}
