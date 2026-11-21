package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

func TestFencedConfirmedResolutionAtomic312(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "resolve-312", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 100, GasUsed: 21000}
	_, err = s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, id, hash, fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	var observationID int64
	if err := s.db.QueryRowContext(ctx, `SELECT MAX(id) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observationID); err != nil {
		t.Fatal(err)
	}
	bad := evidence
	bad.Hash = common.HexToHash("0xbeef")
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, observationID, *fence, bad); err == nil {
		t.Fatal("accepted wrong hash")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("failed rollback: %s %v", status, err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, observationID, *fence, evidence); err != nil {
		t.Fatal(err)
	}
	var proofHash, proofBlock string
	var proofObservation int64
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash,block_hash,observation_id FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofHash, &proofBlock, &proofObservation); err != nil || proofHash != evidence.Hash.Hex() || proofBlock != evidence.BlockHash.Hex() || proofObservation != observationID {
		t.Fatalf("missing canonical recovery proof: %s %s %d %v", proofHash, proofBlock, proofObservation, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("not confirmed: %s %v", status, err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, observationID, *fence, evidence); err == nil {
		t.Fatal("duplicate resolution accepted")
	}
}

func TestFencedConfirmedResolutionRejectsStaleAndSuperseded313(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "resolve-313", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 100, GasUsed: 21000}
	for i := 0; i < 2; i++ {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, id, hash, fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
	}
	var firstID, lastID int64
	if err := s.db.QueryRowContext(ctx, `SELECT MIN(id),MAX(id) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&firstID, &lastID); err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, firstID, *fence, evidence); err == nil {
		t.Fatal("superseded observation accepted")
	}
	if err := s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, lastID, *fence, evidence); err == nil {
		t.Fatal("released fence accepted")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("state mutated: %s %v", status, err)
	}
}
