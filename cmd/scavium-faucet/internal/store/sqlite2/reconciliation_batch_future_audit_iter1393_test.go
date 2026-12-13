package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Exercise the final batch certificate itself, not just the public proof reader.
func TestBatchProof1393RejectsFutureAndLatePreparation(t *testing.T) {
	for _, tc := range []struct{ table, column, where, value string }{
		{"reconciliation_confirmations", "resolved_at", "claim_id", "2999-01-01T00:00:00Z"},
		{"reconciliation_observations", "observed_at", "claim_id", "2999-01-01T00:00:00Z"},
		{"signed_transaction_attempts", "prepared_at", "claim_id", "2999-01-01T00:00:00Z"},
		{"signed_transaction_attempts", "prepared_at", "claim_id", "invalid"},
		{"transactions", "created_at", "request_id", "2999-01-01T00:00:00Z"},
		{"transactions", "updated_at", "request_id", "2999-01-01T00:00:00Z"},
	} {
		t.Run(tc.table+"/"+tc.column+"/"+tc.value, func(t *testing.T) {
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
			if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
				t.Fatalf("valid baseline: %v", err)
			}
			query := "SELECT " + tc.column + " FROM " + tc.table + " WHERE " + tc.where + "=?"
			var original string
			if err := s.db.QueryRowContext(ctx, query, claim).Scan(&original); err != nil {
				t.Fatal(err)
			}
			update := "UPDATE " + tc.table + " SET " + tc.column + "=? WHERE " + tc.where + "=?"
			mutate := func(value string) {
				t.Helper()
				if tc.table == "signed_transaction_attempts" {
					seedHistoricalSignedMutation6569_6(t, s, update, value, claim)
					return
				}
				result, err := s.db.ExecContext(ctx, update, value, claim)
				if err != nil {
					t.Fatalf("seed audit chronology: %v", err)
				}
				if rows, err := result.RowsAffected(); err != nil || rows != 1 {
					t.Fatalf("seed changed %d rows, want one: %v", rows, err)
				}
			}
			mutate(tc.value)
			if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err == nil {
				t.Fatal("accepted corrupted audit chronology")
			}
			mutate(original)
			if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
				t.Fatalf("restored proof rejected: %v", err)
			}
			if rpc.sends != 0 {
				t.Fatal("unexpected broadcast")
			}
		})
	}
}
