package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestPrepareSigned873RejectsMalformedHistoricalIdentity(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"claim leading whitespace", "claim_id", " old873"},
		{"claim trailing whitespace", "claim_id", "old873 "},
		{"sender whitespace", "sender_address", " 0x1234"},
		{"sender malformed", "sender_address", "0xzzzz"},
		{"sender zero address", "sender_address", "0x0000000000000000000000000000000000000000"},
		{"chain text", "chain_id", "broken"},
		{"nonce text", "nonce", "broken"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			addr := common.HexToAddress("0x1234").Hex()
			historicalID := "old873"
			if tc.column == "claim_id" {
				historicalID = tc.value
			}
			for _, id := range []string{historicalID, "new873"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, addr); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,'0x1234',x'01',7,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, historicalID, addr); err != nil {
				t.Fatal(err)
			}
			if tc.column != "claim_id" {
				if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+tc.column+`=? WHERE claim_id=?`, tc.value, historicalID); err != nil {
					t.Fatal(err)
				}
			}
			hash, payload, sender := signedFixture93(t, 8)
			err := s.PrepareSignedTransaction(ctx, "new873", hash, payload, 8, sender, 31337)
			if err == nil || !strings.Contains(err.Error(), "malformed historical identity") {
				t.Fatalf("corrupt journal accepted: %v", err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new873'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("unexpected journal mutation: %d %v", count, err)
			}
		})
	}
}
