package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func isMalformedPreparation880(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "malformed preparation timestamp") || strings.Contains(err.Error(), "malformed unresolved preparation timestamp"))
}

func TestSignedUnresolved880CorruptPreparationBlocksAllRecoveryPaths(t *testing.T) {
	for _, tc := range []struct {
		name     string
		sqlValue string
	}{
		{"empty", "''"}, {"invalid", "'not-a-date'"},
		{"whitespace", "' 2026-01-01T00:00:00Z'"}, {"blob", "x'323032362d30312d30315430303a30303a30305a'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"old880", "new880"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			_, signed, sender := signedFixture93(t, 7)
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('old880','0x1234',?,7,?,31337,`+tc.sqlValue+`)`, signed, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.UnresolvedSignedTransactionCount(ctx); !isMalformedPreparation880(err) {
				t.Fatalf("startup accepted invalid timestamp: %v", err)
			}
			if _, err := s.ListUnresolvedSignedAttempts(ctx); !isMalformedPreparation880(err) {
				t.Fatalf("listing accepted invalid timestamp: %v", err)
			}
			if _, _, err := s.SignedTransactionAttempt(ctx, "old880"); !isMalformedPreparation880(err) {
				t.Fatalf("lookup accepted invalid timestamp: %v", err)
			}
			hash, payload, newSender := signedFixture93(t, 8)
			if err := s.PrepareSignedTransaction(ctx, "new880", hash, payload, 8, newSender, 31337); !isMalformedPreparation880(err) {
				t.Fatalf("preparation accepted invalid timestamp: %v", err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new880'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("new journal rows: %d %v", count, err)
			}
		})
	}
}
