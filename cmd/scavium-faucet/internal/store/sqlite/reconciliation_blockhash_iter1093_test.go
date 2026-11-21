package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

// A successful receipt without a canonical block identity must never resolve a
// signed payout, even when its transaction hash matches the durable journal.
func TestResolution1093DirectRequiresBlockIdentity(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, GasUsed: 21000, Confirmations: 11}
	if err := s.ResolveConfirmedSignedAttempt(ctx, id, proof); err == nil {
		t.Fatal("direct resolution accepted receipt without block hash")
	}
	assertPendingWithoutProof320(t, s, id)
	proof.BlockHash = common.HexToHash("0x1234")
	if err := s.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("valid resolution: %v", err)
	}
}
