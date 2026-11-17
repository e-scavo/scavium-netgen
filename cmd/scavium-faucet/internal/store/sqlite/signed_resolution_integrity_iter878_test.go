package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestSignedResolution878CorruptHistoryBlocksPreparationAndStartup(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"invalid text", "not-a-date"},
		{"empty", ""},
		{"leading space", " 2026-01-02T00:00:00Z"},
		{"integer storage class", 12345},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"old878", "new878"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('old878','0x1234',x'01',7,?,31337,'2026-01-01T00:00:00Z',?)`, common.HexToAddress("0x1234").Hex(), tc.value); err != nil {
				t.Fatal(err)
			}
			if _, err := s.UnresolvedSignedTransactionCount(ctx); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
				t.Fatalf("startup accepted corrupt resolution: %v", err)
			}
			hash, payload, sender := signedFixture93(t, 8)
			if err := s.PrepareSignedTransaction(ctx, "new878", hash, payload, 8, sender, 31337); err == nil || !strings.Contains(err.Error(), "malformed resolution") {
				t.Fatalf("preparation accepted corrupt resolution: %v", err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new878'`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("journal mutated: %d %v", n, err)
			}
		})
	}
}
