package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestFencedConfirmationProofRollback314(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "proof-314", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, id, hash, fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		t.Fatal(err)
	}
	oid, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0xabc"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 100, GasUsed: 21000}
	bad := evidence
	bad.BlockHash = common.Hash{}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, oid, *fence, bad); err == nil {
		t.Fatal("accepted missing canonical block hash")
	}
	bad = evidence
	bad.Hash = common.HexToHash("0xbeef")
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, oid, *fence, bad); err == nil {
		t.Fatal("accepted incorrect signed hash")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&n); err != nil || n != 0 {
		t.Fatalf("rollback left confirmation proof: %d %v", n, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("rollback changed request: %s %v", status, err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, oid, *fence, evidence); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("successful recovery lacks proof: %d %v", n, err)
	}
}
