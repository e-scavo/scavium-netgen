package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Historical resolution cannot predate preparation: otherwise a stale or
// corrupted resolved marker may incorrectly authorize a fresh payout.
func TestSignedResolution879ChronologyBlocksPreparationAndStartup(t *testing.T) {
	for _, tc := range []struct{ name, prepared, resolved string }{
		{"resolved before prepared", "2026-01-03T00:00:00Z", "2026-01-02T00:00:00Z"},
		{"invalid preparation", "not-a-time", "2026-01-04T00:00:00Z"},
		{"empty preparation", "", "2026-01-04T00:00:00Z"},
		{"noncanonical preparation", " 2026-01-01T00:00:00Z", "2026-01-04T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"old879", "new879"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('old879','0x1234',x'01',7,?,31337,?,?)`, common.HexToAddress("0x1234").Hex(), tc.prepared, tc.resolved); err != nil {
				t.Fatal(err)
			}
			if _, err := s.UnresolvedSignedTransactionCount(ctx); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
				t.Fatalf("startup accepted impossible chronology: %v", err)
			}
			hash, payload, sender := signedFixture93(t, 8)
			if err := s.PrepareSignedTransaction(ctx, "new879", hash, payload, 8, sender, 31337); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
				t.Fatalf("preparation accepted impossible chronology: %v", err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new879'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("journal mutated: %d %v", count, err)
			}
		})
	}
}
