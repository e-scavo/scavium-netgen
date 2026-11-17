package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The second RPC inspection must not authorize a receipt whose canonical
// payload differs from the first *durably recorded* observation. Faults are
// observation-gated, not tied to fragile RPC call counts.
type receiptDriftRPC828 struct {
	*reconciliationRPC86
	db       *sql.DB
	claim    string
	drift    func(*types.Receipt)
	injected bool
}

func (r *receiptDriftRPC828) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	receipt, err := r.reconciliationRPC86.TransactionReceipt(ctx, hash)
	if err != nil || receipt == nil {
		return receipt, err
	}
	if committedObservation818(r.db, r.claim) {
		r.injected = true
		clone := *receipt
		r.drift(&clone)
		return &clone, nil
	}
	return receipt, nil
}

func TestFencedRecovery828RejectsReceiptDriftAfterDurableObservation(t *testing.T) {
	cases := []struct {
		name  string
		drift func(*types.Receipt)
	}{
		{"gas-used", func(r *types.Receipt) { r.GasUsed++ }},
		{"status-reverted", func(r *types.Receipt) { r.Status = types.ReceiptStatusFailed }},
		{"block-hash", func(r *types.Receipt) { r.BlockHash = common.HexToHash("0x1234") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, base := recoveryFixture817(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "receipt-drift-828", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &receiptDriftRPC828{reconciliationRPC86: base, db: s.db, claim: claim, drift: tc.drift}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
				t.Fatal("receipt drift authorized payout confirmation")
			}
			if !rpc.injected {
				t.Fatal("drift not injected after durable observation")
			}
			assertPendingWithoutProof320(t, s, claim)
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&n); err != nil || n != 1 {
				t.Fatalf("expected one durable observation: n=%d err=%v", n, err)
			}
			if base.sends != 0 {
				t.Fatal("receipt drift caused rebroadcast")
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, base, claim, 3, *fence); err != nil {
				t.Fatalf("stable canonical evidence failed to recover: %v", err)
			}
			var proofs int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
				t.Fatalf("expected one confirmation proof: proofs=%d err=%v", proofs, err)
			}
			if base.sends != 0 {
				t.Fatal("recovery broadcast payout")
			}
		})
	}
}
