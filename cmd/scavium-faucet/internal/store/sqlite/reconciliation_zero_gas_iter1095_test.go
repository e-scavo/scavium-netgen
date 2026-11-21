package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

// A successful mined EVM transaction cannot consume zero gas. Reject it at
// both the public boundary and the shared transactional boundary.
func TestResolution1095RejectsZeroGasAtBothBoundaries(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, Confirmations: 11, GasUsed: 0}
	if err := s.ResolveConfirmedSignedAttempt(ctx, id, proof); err == nil {
		t.Fatal("accepted zero gas directly")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = resolveConfirmedSignedAttemptTx(ctx, tx, id, proof); err == nil {
		t.Fatal("shared helper accepted zero gas")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, s, id)
	proof.GasUsed = 21000
	if err = s.ResolveConfirmedSignedAttempt(ctx, id, proof); err != nil {
		t.Fatalf("valid retry: %v", err)
	}
}
