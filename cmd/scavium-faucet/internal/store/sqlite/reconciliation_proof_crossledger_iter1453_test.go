package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1452-1453: a proof that was valid when committed cannot continue to
// authorize a payout if a second claim later acquires the same EVM identity.
// This is intentionally tested after a successful canonical RPC resolution.
func TestProofCrossLedger1453RejectsConflictingTransfer(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "proof-crossledger-1453", time.Minute)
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
	// SQLite's UNIQUE(tx_hash) is case-sensitive. A historical transfer
	// with an upper-case hex representation is a distinct SQL value but
	// refers to the same EVM transaction.
	_, err = s.db.ExecContext(ctx, `INSERT INTO transactions
        (request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at,token_id)
        SELECT 'conflicting-claim-1453', upper(tx_hash),from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at,token_id
        FROM transactions WHERE request_id=?`, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err == nil {
		t.Fatal("certified conflicting transfer ownership")
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM transactions WHERE request_id='conflicting-claim-1453'`); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
		t.Fatalf("valid proof not restored: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

// Iter1453: a second resolved signed attempt with the same payload identity
// cannot certify a different claim, even if its metadata is otherwise valid.
func TestProofCrossLedger1453RejectsConflictingSignedJournal(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "proof-signed-1453", time.Minute)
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
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts
        (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at)
        SELECT 'conflicting-signed-1453',upper(tx_hash),signed_tx,nonce+1,sender_address,chain_id,prepared_at,resolved_at
        FROM signed_transaction_attempts WHERE claim_id=?`, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err == nil {
		t.Fatal("certified conflicting signed ownership")
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM signed_transaction_attempts WHERE claim_id='conflicting-signed-1453'`); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proofs, 3); err != nil {
		t.Fatalf("valid proof not restored: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
