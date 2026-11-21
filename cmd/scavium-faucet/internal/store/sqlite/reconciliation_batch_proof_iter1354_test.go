package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestBatchFinalProof1354RejectsTampering(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-proof-1354", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var observationID int64
	if err := s.db.QueryRowContext(ctx, `SELECT observation_id FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&observationID); err != nil {
		t.Fatal(err)
	}
	proof := map[string]int64{claim: observationID}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proof); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET tx_hash=? WHERE claim_id=?`, common.HexToHash("0x1234").Hex(), claim); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proof); err == nil {
		t.Fatal("accepted substituted transaction proof")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET tx_hash=? WHERE claim_id=?`, hash, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proof); err != nil {
		t.Fatal(err)
	}
	// Iter1355: an otherwise linked proof with invalid receipt metadata
	// cannot certify a completed batch.
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET gas_used=0 WHERE claim_id=?`, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proof); err == nil {
		t.Fatal("accepted invalid gas metadata")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET gas_used=21000 WHERE claim_id=?`, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proof); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM reconciliation_confirmations WHERE claim_id=?`, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1354(ctx, *fence, proof); err == nil {
		t.Fatal("accepted deleted confirmation proof")
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
