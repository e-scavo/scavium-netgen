package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Two independent signed payouts must be observable in one bounded pass.
// Neither absent receipt permits rebroadcast or release of a nonce.
func TestFencedBatchMultipleUnmined326(t *testing.T) {
	s, first := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var signed []byte
	var chainID int64
	var prepared string
	if err := s.db.QueryRowContext(ctx, `SELECT signed_tx,chain_id,prepared_at FROM signed_transaction_attempts WHERE claim_id=?`, first).Scan(&signed, &chainID, &prepared); err != nil {
		t.Fatal(err)
	}
	var original types.Transaction
	if err := original.UnmarshalBinary(signed); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	second, err := types.SignTx(&original, types.NewEIP155Signer(big.NewInt(chainID)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := second.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	claim := testClaim("batch-multiple-326")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,?,?,?,?,?)`, claim.ID, second.Hash().Hex(), raw, int64(second.Nonce()), crypto.PubkeyToAddress(key.PublicKey).Hex(), chainID, prepared); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "batch-multiple-326", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 2)
	if err == nil || summary.Inspected != 0 || summary.Unresolved != 0 || summary.Resolved != 0 {
		t.Fatalf("summary=%+v err=%v", summary, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("observations=%d err=%v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("proofs=%d err=%v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	for _, id := range []string{first, claim.ID} {
		var status string
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
			t.Fatalf("claim %s status=%s err=%v", id, status, err)
		}
	}
}
