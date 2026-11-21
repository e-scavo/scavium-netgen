package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

// The shared transaction helper must enforce the same canonical block
// identity as the public API, even when an internal caller bypasses preflight.
func TestResolution1094HelperRequiresBlockIdentity(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, GasUsed: 21000, Confirmations: 11}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolveConfirmedSignedAttemptTx(ctx, tx, id, proof); err == nil {
		t.Fatal("shared helper accepted receipt without block hash")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, s, id)
	proof.BlockHash = common.HexToHash("0x1234")
	if err := s.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("valid resolution: %v", err)
	}
}
