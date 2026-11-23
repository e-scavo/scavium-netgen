package sqlite

import (
	"context"
	"testing"
)

func TestSendingExit1987RejectsCorruptTokenMetadata(t *testing.T) {
	for _, tc := range []struct{ name, update string }{
		{"unknown-type", `token_type='invalid'`},
		{"blob-type", `token_type=CAST('native' AS BLOB)`},
		{"blob-contract", `token_address=CAST('' AS BLOB)`},
		{"invalid-erc20", `token_type='erc20',token_address='0x1234'`},
		{"zero-erc20", `token_type='erc20',token_address='0x0000000000000000000000000000000000000000'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('token-1987','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET `+tc.update+` WHERE id='token-1987'`)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "token-1987"); err == nil {
				t.Fatal("release accepted corrupt token metadata")
			}
			if err = s.Fail(ctx, "token-1987", "retry", 3); err == nil {
				t.Fatal("fail accepted corrupt token metadata")
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='token-1987'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("corrupt claim transitioned: %s", status)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET token_type='native',token_address='' WHERE id='token-1987'`)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "token-1987"); err != nil {
				t.Fatalf("repaired release: %v", err)
			}
		})
	}
}
