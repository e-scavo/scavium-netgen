package sqlite

import (
	"context"
	"math"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1090: even a future internal caller bypassing the public preflight
// cannot write an unrepresentable confirmation count through the shared helper.
func TestResolution1090SharedHelperRejectsOverflowBeforeWrites(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: math.MaxUint64}
	if err = resolveConfirmedSignedAttemptTx(ctx, tx, id, proof); err == nil {
		t.Fatal("helper accepted overflow")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, s, id)
	proof.Confirmations = 11
	if err = s.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("subsequent valid resolution: %v", err)
	}
	var resolved int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil || resolved != 1 {
		t.Fatalf("resolved=%d err=%v", resolved, err)
	}
}
