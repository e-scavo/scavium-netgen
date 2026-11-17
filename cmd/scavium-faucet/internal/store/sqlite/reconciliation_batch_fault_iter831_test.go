package sqlite

import (
	"context"
	"testing"
	"time"
)

// Batch recovery must preserve the same durable first-observation boundary
// as the operator path for every second-inspection RPC failure mode.
func TestFencedRecovery831BatchSecondReadFaultMatrixAndRetry(t *testing.T) {
	for _, mode := range []string{"receipt-missing", "receipt-rpc-error", "header-missing", "header-rpc-error", "header-reorg"} {
		t.Run(mode, func(t *testing.T) {
			store, claim, base := recoveryFixture817(t)
			defer store.Close()
			ctx := context.Background()
			fence, err := store.AcquireReconciliationFence(ctx, "batch-fault-831", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &secondReadFaultRPC829{reconciliationRPC86: base, mode: mode, observed: func() bool { return committedObservation818(store.db, claim) }}
			summary, err := store.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 10)
			if err == nil || summary.Resolved != 0 || summary.Unresolved != 1 || summary.Inspected != 1 {
				t.Fatalf("unexpected fail-closed summary=%+v err=%v", summary, err)
			}
			if !rpc.injected {
				t.Fatal("second inspection fault was not exercised")
			}
			assertPendingWithoutProof320(t, store, claim)
			var observations int
			if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil || observations != 1 {
				t.Fatalf("expected one durable observation: count=%d err=%v", observations, err)
			}
			if base.sends != 0 {
				t.Fatal("ambiguous batch recovery broadcast a payout")
			}
			recovered, err := store.ReconcileConfirmedSignedTransactionsFenced(ctx, base, 3, *fence, 10)
			if err != nil || recovered.Resolved != 1 || recovered.Unresolved != 0 {
				t.Fatalf("stable evidence recovery: summary=%+v err=%v", recovered, err)
			}
			var proofs int
			if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("expected one durable proof: count=%d err=%v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("stable recovery rebroadcast a payout")
			}
		})
	}
}
