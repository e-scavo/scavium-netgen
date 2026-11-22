package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter1844-1845: a syntactically valid RFC3339 timestamp is not necessarily
// credible signed EVM journal evidence. Both recovery and payout gates reject it.
func TestSignedJournal1844PreEVMTimestampsFailClosed(t *testing.T) {
	for _, tc := range []struct{ name, prepared, resolved string }{
		{"year-zero-preparation", "0000-01-01T00:00:00Z", "2026-11-22T12:00:00Z"},
		{"pre-evm-preparation", "1999-12-31T23:59:59Z", "2026-11-22T12:00:00Z"},
		{"year-zero-resolution", "0000-01-01T00:00:00Z", "0000-01-01T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,?,?,?)`, "historical1844", "0x"+strings.Repeat("1", 64), []byte{1}, 1844, "0x"+strings.Repeat("2", 40), 31337, tc.prepared, tc.resolved)
			if err != nil {
				t.Fatal(err)
			}
			if err := rejectMalformedSignedResolution878(ctx, s.db); err == nil {
				t.Fatal("recovery accepted impossible historical evidence")
			}
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if err := inspectPayoutReservationBlockers(ctx, tx); err == nil {
				t.Fatal("payout accepted impossible historical evidence")
			}
		})
	}
}
