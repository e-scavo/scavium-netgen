package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2323-2327: a remote provider can change between the two canonical
// inspections. Never treat the first, durable observation as authorization
// to commit when the second response is inconsistent or unavailable.
type driftingRPC2323 struct {
	*reconciliationRPC86
	receipts int
	change   func(*driftingRPC2323)
}

func (r *driftingRPC2323) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.receipts++
	if r.receipts == 2 {
		r.change(r)
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

func TestRecovery2323To2327SecondRPCDriftFailsClosed(t *testing.T) {
	cases := []struct {
		name   string
		change func(*driftingRPC2323)
	}{
		{"2323-transport-disappears", func(r *driftingRPC2323) { r.receiptErr = errors.New("rpc disconnected on second read") }},
		{"2324-reorg-block-hash", func(r *driftingRPC2323) {
			r.receipt = &types.Receipt{TxHash: r.receipt.TxHash, BlockHash: common.HexToHash("0x1234"), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
		}},
		{"2325-reverted-second-receipt", func(r *driftingRPC2323) { cp := *r.receipt; cp.Status = types.ReceiptStatusFailed; r.receipt = &cp }},
		{"2326-chain-changes", func(r *driftingRPC2323) { r.chainID = 31338 }},
		{"2327-confirmations-drop", func(r *driftingRPC2323) { r.height = 100 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "drift-2323", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			base, err := recovery815RPC(s, claim)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &driftingRPC2323{reconciliationRPC86: base, change: tc.change}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
				t.Fatal("second RPC drift authorized resolution")
			}
			if rpc.receipts < 2 {
				t.Fatalf("second inspection was not reached: %d receipt reads", rpc.receipts)
			}
			assertPendingWithoutProof320(t, s, claim)
			if rpc.sends != 0 {
				t.Fatalf("broadcast during recovery: %d", rpc.sends)
			}
			good, err := recovery815RPC(s, claim)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.InspectRecordAndResolveConfirmedFenced(ctx, good, claim, 3, *fence); err != nil {
				t.Fatalf("canonical retry: %v", err)
			}
			if good.sends != 0 {
				t.Fatal("retry broadcast signed transaction")
			}
			var proofs, txs int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?", claim).Scan(&proofs); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE request_id=?", claim).Scan(&txs); err != nil {
				t.Fatal(err)
			}
			if proofs != 1 || txs != 1 {
				t.Fatalf("duplicate/missing resolution: proofs=%d txs=%d", proofs, txs)
			}
		})
	}
}
