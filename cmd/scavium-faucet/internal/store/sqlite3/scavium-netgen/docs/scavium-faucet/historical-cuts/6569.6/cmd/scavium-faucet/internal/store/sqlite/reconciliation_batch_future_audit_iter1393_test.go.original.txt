package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
	"time"
)

// Exercise the final batch certificate itself, not just the public proof reader.
func TestBatchProof1393RejectsFutureAndLatePreparation(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "audit-1393", time.Minute)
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
	for _, tc := range []struct{ table, column, where, value string }{
		{"reconciliation_confirmations", "resolved_at", "claim_id", "2999-01-01T00:00:00Z"},
		{"reconciliation_observations", "observed_at", "claim_id", "2999-01-01T00:00:00Z"},
		{"signed_transaction_attempts", "prepared_at", "claim_id", "2999-01-01T00:00:00Z"},
		{"signed_transaction_attempts", "prepared_at", "claim_id", "invalid"},
		{"transactions", "created_at", "request_id", "2999-01-01T00:00:00Z"},
		{"transactions", "updated_at", "request_id", "2999-01-01T00:00:00Z"},
	} {
		t.Run(tc.table+"/"+tc.column+"/"+tc.value, func(t *testing.T) {
			query := "SELECT " + tc.column + " FROM " + tc.table + " WHERE " + tc.where + "=?"
			var original string
			if err := s.db.QueryRowContext(ctx, query, claim).Scan(&original); err != nil {
				t.Fatal(err)
			}
			update := "UPDATE " + tc.table + " SET " + tc.column + "=? WHERE " + tc.where + "=?"
			if _, err := s.db.ExecContext(ctx, update, tc.value, claim); err != nil {
				t.Skipf("schema rejected mutation: %v", err)
			}
			if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err == nil {
				t.Fatal("accepted corrupted audit chronology")
			}
			if _, err := s.db.ExecContext(ctx, update, original, claim); err != nil {
				t.Fatal(err)
			}
			if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
				t.Fatalf("restored proof rejected: %v", err)
			}
		})
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
