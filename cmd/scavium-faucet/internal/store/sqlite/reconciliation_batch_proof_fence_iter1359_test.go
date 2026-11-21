package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A durable confirmation is not operator authority: a revoked fence must
// invalidate proof inspection even when all receipt columns remain correct.
func TestBatchProof1359RequiresLiveFence(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-proof-1359", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1); err != nil || summary.Resolved != 1 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var id int64
	if err := s.db.QueryRowContext(ctx, `SELECT observation_id FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&id); err != nil {
		t.Fatal(err)
	}
	proofs := map[string]int64{claim: id}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proofs); err == nil {
		t.Fatal("accepted valid receipt under revoked operator fence")
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
