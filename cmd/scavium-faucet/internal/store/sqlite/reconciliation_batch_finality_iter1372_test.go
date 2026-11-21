package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The final durable proof must preserve the requested finality threshold,
// not merely one confirmation. Simulate a persisted proof being corrupted
// after a valid canonical RPC resolution, without broadcasting again.
func TestBatchProof1372RejectsReducedDurableFinality(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "finality-1372", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || result.Resolved != 1 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	var id int64
	if err := s.db.QueryRowContext(ctx, `SELECT observation_id FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&id); err != nil {
		t.Fatal(err)
	}
	proofs := map[string]int64{claim: id}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET confirmations=1 WHERE claim_id=?`, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err == nil {
		t.Fatal("accepted proof below required finality")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET confirmations=3 WHERE claim_id=?`, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 0); err == nil {
		t.Fatal("accepted zero finality")
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
