package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Batch recovery must apply the same two-inspection receipt identity check as
// operator recovery. These faults are injected after the first observation is
// committed, rather than at a fixed RPC invocation count.
func TestFencedRecovery830BatchRejectsDurableReceiptDrift(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*types.Receipt)
	}{
		{"gas-used", func(r *types.Receipt) { r.GasUsed++ }},
		{"receipt-status", func(r *types.Receipt) { r.Status = types.ReceiptStatusFailed }},
		{"block-hash", func(r *types.Receipt) { r.BlockHash = common.HexToHash("0x830") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, claim, base := recoveryFixture817(t)
			defer store.Close()
			ctx := context.Background()
			fence, err := store.AcquireReconciliationFence(ctx, "batch-drift-830", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &receiptDriftRPC828{reconciliationRPC86: base, db: store.db, claim: claim, drift: tc.mutate}
			summary, err := store.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 10)
			if err == nil || summary.Resolved != 0 {
				t.Fatalf("batch accepted changed canonical receipt: summary=%+v err=%v", summary, err)
			}
			if !rpc.injected {
				t.Fatal("batch did not reach the second receipt inspection")
			}
			assertPendingWithoutProof320(t, store, claim)
			if base.sends != 0 {
				t.Fatal("batch rebroadcast an uncertain signed payout")
			}
			// A subsequent independent batch with stable canonical evidence may
			// confirm the same attempt without sending a new transaction.
			recovered, err := store.ReconcileConfirmedSignedTransactionsFenced(ctx, base, 3, *fence, 10)
			if err != nil || recovered.Resolved != 1 {
				t.Fatalf("stable batch recovery: summary=%+v err=%v", recovered, err)
			}
			var proofs int
			if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("expected exactly one durable proof: proofs=%d err=%v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("stable batch recovery rebroadcast a signed payout")
			}
		})
	}
}
