package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

// A malformed historical observation cannot disappear behind a later valid
// observation merely because SQLite TEXT equality ignores BLOB identities.
func TestFencedConfirmationRejectsHiddenBlobObservation316(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "resolve-316", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, id, hash, fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
	}
	var first, latest int64
	if err := s.db.QueryRowContext(ctx, `SELECT MIN(id),MAX(id) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&first, &latest); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET claim_id=CAST(? AS BLOB) WHERE id=?`, id, first); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 100, GasUsed: 21000}
	err = s.ResolveConfirmedSignedAttemptFenced(ctx, id, latest, *fence, evidence)
	if err == nil || !strings.Contains(err.Error(), "non-text observation") {
		t.Fatalf("hidden malformed observation accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("state changed: %s %v", status, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("proof inserted after rejection: %d %v", count, err)
	}
}
