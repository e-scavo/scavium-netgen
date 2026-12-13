package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestLegacy2861QueuedTokenStorageFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, tokenType, tokenAddress string
		blobType, blobAddress         bool
	}{
		{"blob_native_type", "native", "", true, false},
		{"blob_contract", "erc20", "0x1234567890123456789012345678901234567890", false, true},
		{"invalid_contract", "erc20", "not-an-address", false, false},
		{"zero_contract", "erc20", "0x0000000000000000000000000000000000000000", false, false},
		{"unknown_type", "unknown", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			insert := `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,created_at,updated_at,next_attempt_at) VALUES(?,?,'1',?,?, 'queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`
			if _, err = s.db.ExecContext(ctx, insert, "eligible-2861", "0x1234567890123456789012345678901234567890", "native", "", nil); err != nil {
				t.Fatal(err)
			}
			typeExpr, addrExpr := "?", "?"
			if tc.blobType {
				typeExpr = "CAST(? AS BLOB)"
			}
			if tc.blobAddress {
				addrExpr = "CAST(? AS BLOB)"
			}
			query := `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,created_at,updated_at,next_attempt_at) VALUES('deferred-2861','0x1234567890123456789012345678901234567890','1',` + typeExpr + `,` + addrExpr + `,'queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','2099-01-01T00:00:00Z')`
			if _, err = s.db.ExecContext(ctx, query, tc.tokenType, tc.tokenAddress); err != nil {
				t.Fatal(err)
			}
			if _, err = s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "queued chronology") {
				t.Fatalf("accepted invalid token: %v", err)
			}
			var sending int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
				t.Fatalf("partial reservation %d: %v", sending, err)
			}
		})
	}
}
