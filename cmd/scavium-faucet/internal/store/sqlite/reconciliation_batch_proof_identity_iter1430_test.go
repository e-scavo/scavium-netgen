package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1430: diagnostic journal inspection must remain compatible, but the
// durable batch certificate must reject a second claim sharing a signed EVM
// identity. A conflicting historical row must not authorize payout success.
func TestBatchProof1430RejectsCrossClaimSignedIdentity(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "proof-1430", time.Minute)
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
	var id int64
	if err := s.db.QueryRowContext(ctx, `SELECT observation_id FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&id); err != nil {
		t.Fatal(err)
	}
	proof := map[string]int64{claim: id}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proof, 3); err != nil {
		t.Fatal(err)
	}
	// The competing row has no valid confirmation. Only its signed identity is
	// relevant, and it must not be silently ignored by the certificate reader.
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at)
 SELECT 'foreign-1430','0x' || hex(zeroblob(32)),signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, claim)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proof, 3); err == nil {
		t.Fatal("accepted cross-claim signed identity reuse")
	}
	// Iter1431: EVM addresses and transaction hashes are hexadecimal and
	// case-insensitive. SQLite text comparison must not allow a competing
	// historical identity to evade authorization through uppercase encoding.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET sender_address=upper(sender_address) WHERE claim_id='foreign-1430'`); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proof, 3); err == nil {
		t.Fatal("accepted cross-claim nonce reuse with differently cased sender")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET nonce=nonce+1, tx_hash=upper(tx_hash) WHERE claim_id='foreign-1430'`); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proof, 3); err != nil {
		t.Fatalf("different nonce and hash incorrectly rejected: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=? WHERE claim_id='foreign-1430'`, strings.ToUpper(hash)); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proof, 3); err == nil {
		t.Fatal("accepted cross-claim hash reuse with differently cased hash")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash='0x' || hex(zeroblob(32)) WHERE claim_id='foreign-1430'`); err != nil {
		t.Fatal(err)
	}
	// A distinct nonce must not poison an unrelated historical identity.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id='foreign-1430'`); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proof, 3); err != nil {
		t.Fatalf("unrelated nonce incorrectly rejected: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM signed_transaction_attempts WHERE claim_id='foreign-1430'`); err != nil {
		t.Fatal(err)
	}
	if err := s.validateResolvedBatchProofs1372(ctx, *fence, proof, 3); err != nil {
		t.Fatalf("valid proof not restored: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
