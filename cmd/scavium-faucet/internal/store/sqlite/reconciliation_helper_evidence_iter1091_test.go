package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

func TestResolution1091SharedHelperRequiresCanonicalReceipt(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	base := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 11}
	cases := []struct {
		name   string
		change func(*chain.SignedAttemptInspection)
	}{
		{"missing receipt", func(e *chain.SignedAttemptInspection) { e.ReceiptFound = false }},
		{"unconfirmed", func(e *chain.SignedAttemptInspection) { e.Confirmed = false }},
		{"reverted", func(e *chain.SignedAttemptInspection) { e.Reverted = true }},
		{"missing hash", func(e *chain.SignedAttemptInspection) { e.Hash = common.Hash{} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			e := base
			tc.change(&e)
			if err := resolveConfirmedSignedAttemptTx(ctx, tx, id, e); err == nil {
				t.Fatal("shared helper accepted invalid receipt")
			}
			if err := tx.Rollback(); err != nil {
				t.Fatal(err)
			}
			assertPendingWithoutProof320(t, s, id)
		})
	}
	if err := s.ResolveConfirmedSignedAttempt(ctx, id, base); err != nil {
		t.Fatalf("valid evidence: %v", err)
	}
}
