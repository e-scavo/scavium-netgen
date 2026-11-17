package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// A resolved row with impossible chronology must not disappear from the
// recovery inventory merely because a different, valid attempt is pending.
func TestSignedRecovery881RejectsCorruptResolvedHistoryAcrossReadPaths(t *testing.T) {
	for _, tc := range []struct {
		name     string
		resolved any
	}{
		{"unparseable", "not-a-time"},
		{"before preparation", "2025-12-31T23:59:59Z"},
		{"wrong storage class", int64(42)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"old881", "pending881"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			hash, payload, sender := signedFixture93(t, 11)
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('old881',?,?,11,?,31337,'2026-01-01T00:00:00Z',?)`, hash.Hex(), payload, sender.Hex(), tc.resolved); err != nil {
				t.Fatal(err)
			}
			hash2, payload2, sender2 := signedFixture93(t, 12)
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('pending881',?,?,12,?,31337,'2026-01-02T00:00:00Z')`, hash2.Hex(), payload2, sender2.Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ListUnresolvedSignedAttempts(ctx); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
				t.Fatalf("listing ignored resolved corruption: %v", err)
			}
			if _, _, err := s.SignedTransactionAttempt(ctx, "pending881"); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
				t.Fatalf("lookup ignored resolved corruption: %v", err)
			}
			if _, err := s.UnresolvedSignedTransactionCount(ctx); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
				t.Fatalf("startup ignored resolved corruption: %v", err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&n); err != nil || n != 2 {
				t.Fatalf("read-only recovery modified journal: count=%d err=%v", n, err)
			}
		})
	}
}
