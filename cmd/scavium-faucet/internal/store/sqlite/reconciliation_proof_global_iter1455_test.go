package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1454-1455: a valid payout proof must not certify a database whose
// unrelated historical payout inventory contains conflicting EVM ownership.
func TestProofGlobalOwnership1455(t *testing.T) {
	for _, mode := range []string{"transfer-duplicate", "cross-ledger"} {
		t.Run(mode, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "global-proof-1455", time.Minute)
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
			// The conflict is deliberately unrelated to the certified claim.
			_, err = s.db.ExecContext(ctx, `INSERT INTO transactions
     (request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at,token_id)
     SELECT 'unrelated-1455-a','0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at,token_id
     FROM transactions WHERE request_id=?`, claim)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "transfer-duplicate" {
				_, err = s.db.ExecContext(ctx, `INSERT INTO transactions
     (request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at,token_id)
     SELECT 'unrelated-1455-b','0xAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at,token_id
     FROM transactions WHERE request_id=?`, claim)
			} else {
				_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts
     (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at)
     SELECT 'unrelated-1455-b','0xAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA',signed_tx,nonce+10,sender_address,chain_id,prepared_at,resolved_at
     FROM signed_transaction_attempts WHERE claim_id=?`, claim)
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err == nil {
				t.Fatal("certified unrelated conflicting historical ownership")
			}
			if _, err := s.db.ExecContext(ctx, `DELETE FROM transactions WHERE request_id LIKE 'unrelated-1455-%'`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `DELETE FROM signed_transaction_attempts WHERE claim_id LIKE 'unrelated-1455-%'`); err != nil {
				t.Fatal(err)
			}
			if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
				t.Fatalf("valid proof not restored: %v", err)
			}
			if rpc.sends != 0 {
				t.Fatal("unexpected broadcast")
			}
		})
	}
}
