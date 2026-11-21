package sqlite

import (
	"context"
	"math"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1089: the legacy terminal writer must reject a confirmation count which
// cannot be represented by SQLite INTEGER before changing any durable state.
func TestResolution1089RejectsConfirmationOverflowAtomically(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: math.MaxUint64}
	if err := s.ResolveConfirmedSignedAttempt(ctx, id, proof); err == nil {
		t.Fatal("overflow accepted")
	}
	assertPendingWithoutProof320(t, s, id)
	var unresolved int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("unresolved=%d err=%v", unresolved, err)
	}
	proof.Confirmations = 11
	if err := s.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("valid resolution after rejected overflow: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("transactions=%d err=%v", count, err)
	}
}
