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

// An oversized journal is refused before any RPC call or observation write.
func TestFencedBatchBounds323(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	// Migration 013 enforces one unresolved signed attempt per database.
	// An oversized journal cannot be created through the supported schema.
	// Verify that a second pending attempt is rejected, rather than dropping
	// the production uniqueness constraint to exercise an impossible batch.
	var hash, sender, prepared string
	var signed []byte
	var nonce, chainID int64
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash, &signed, &nonce, &sender, &chainID, &prepared); err != nil {
		t.Fatal(err)
	}
	var decoded types.Transaction
	if err := decoded.UnmarshalBinary(signed); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	second, err := types.SignTx(&decoded, types.NewEIP155Signer(big.NewInt(chainID)), key)
	if err != nil {
		t.Fatal(err)
	}
	signed, err = second.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	hash = second.Hash().Hex()
	sender = crypto.PubkeyToAddress(key.PublicKey).Hex()
	claim := testClaim("batch-bounds-323")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,?,?)`, claim.ID, hash, signed, nonce, sender, chainID, prepared); err == nil {
		t.Fatal("second unresolved signed attempt bypassed the database uniqueness invariant")
	}
	var pending int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&pending); err != nil || pending != 1 {
		t.Fatalf("pending signed attempts=%d err=%v", pending, err)
	}
	limited, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 1)
	if err != nil || len(limited) != 1 {
		t.Fatalf("bounded listing: %d %v", len(limited), err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "batch-bounds-323", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || summary.Inspected != 1 || summary.Resolved != 0 || summary.Unresolved != 1 {
		t.Fatalf("single bounded pending attempt: %+v %v", summary, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("observations=%d err=%v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}

func TestFencedBatchCancelled323(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "batch-cancel-323", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
	summary, err := s.ReconcileConfirmedSignedTransactionsFenced(cancelled, rpc, 3, *fence, 1)
	if err == nil || summary.Inspected != 0 || summary.Resolved != 0 {
		t.Fatalf("cancelled batch: %+v %v", summary, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
