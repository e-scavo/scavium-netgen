package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// A direct caller must not finalize a payout using a receipt whose success
// or canonical metadata cannot be proven. These failures must precede writes.
func TestFencedConfirmationRequiresSuccessfulFingerprintedReceipt1335(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "receipt-proof-1335", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	good := chain.SignedAttemptInspection{
		Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"),
		ReceiptFound: true, Confirmed: true, Confirmations: 4,
		BlockNumber: 100, GasUsed: 21000, ReceiptStatus: 1,
		ReceiptEvidenceHash: common.HexToHash("0x1335"),
	}
	cases := []struct {
		name   string
		modify func(*chain.SignedAttemptInspection)
	}{
		{"missing execution status", func(v *chain.SignedAttemptInspection) { v.ReceiptStatus = 0 }},
		{"reverted execution status", func(v *chain.SignedAttemptInspection) { v.ReceiptStatus = 2 }},
		{"missing receipt fingerprint", func(v *chain.SignedAttemptInspection) { v.ReceiptEvidenceHash = common.Hash{} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bad := good
			tc.modify(&bad)
			if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, 1, *fence, bad); err == nil {
				t.Fatal("accepted invalid receipt")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("request changed: %s %v", status, err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&n); err != nil || n != 0 {
				t.Fatalf("confirmation proof written: %d %v", n, err)
			}
		})
	}
}
