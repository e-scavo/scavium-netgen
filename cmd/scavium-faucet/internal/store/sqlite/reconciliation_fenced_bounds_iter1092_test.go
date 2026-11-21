package sqlite

import (
	"context"
	"math"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1092: an impossible confirmation count is rejected before the fenced
// path can acquire a SQLite writer reservation or create a proof record.
func TestResolution1092FencedOverflowRejectsBeforeWrites(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	proof := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x01"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, GasUsed: 21000, Confirmations: math.MaxUint64}
	token := ReconciliationFence{Owner: "owner-1092", Generation: 1}
	start := time.Now()
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, 1, token, proof); err == nil {
		t.Fatal("accepted overflow")
	}
	if time.Since(start) > time.Second*10 {
		t.Fatal("overflow rejection unexpectedly blocked")
	}
	assertPendingWithoutProof320(t, s, id)
}
