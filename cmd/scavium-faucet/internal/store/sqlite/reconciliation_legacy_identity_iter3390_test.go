package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// Iter3390: the legacy direct operator entry point must not bypass the
// exact-identity validation enforced by the fenced confirmation path.
func TestRecovery3390LegacyDirectRejectsMalformedIdentity(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, "SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?", id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	valid := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, BlockNumber: 100, GasUsed: 21000, Confirmations: 3}
	bad := []string{" " + id, id + "\u200b", id + "\ufffd", id + string([]byte{0xff})}
	for _, claimID := range bad {
		if err := s.ResolveConfirmedSignedAttempt(ctx, claimID, valid); err == nil || !strings.Contains(err.Error(), "confirmed on-chain evidence required") {
			t.Fatalf("identity %q: %v", claimID, err)
		}
	}
	assertPendingWithoutProof320(t, s, id)
}

// Iter3391: shared transactional helper must reject malformed identities
// even if a future internal caller bypasses the outer operator entry point.
func TestRecovery3391SharedResolverRejectsMalformedIdentity(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, "SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?", id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	valid := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, BlockNumber: 100, GasUsed: 21000, Confirmations: 3}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, claimID := range []string{id + "\u200b", id + "\ufffd", id + string([]byte{0xfe})} {
		if err := resolveConfirmedSignedAttemptTx(ctx, tx, claimID, valid); err == nil || !strings.Contains(err.Error(), "confirmed signed receipt evidence required") {
			t.Fatalf("helper identity %q: %v", claimID, err)
		}
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, s, id)
}
