package sqlite

import (
	"context"
	"testing"
)

// Iter2868: unsigned exits must reject invalid UTF-8 token evidence even
// though SQLite stores it with TEXT affinity and Go Scan coerces the bytes.
func TestSendingExit2868RejectsInvalidUTF8TokenEvidence(t *testing.T) {
	for _, column := range []string{"token_type", "token_address"} {
		t.Run(column, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('token-2868','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `UPDATE requests SET `+column+`=CAST(x'ff' AS TEXT) WHERE id='token-2868'`); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "token-2868"); err == nil {
				t.Fatal("release accepted invalid UTF-8 token evidence")
			}
			if err = s.Fail(ctx, "token-2868", "retry", 3); err == nil {
				t.Fatal("fail accepted invalid UTF-8 token evidence")
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='token-2868'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("partial transition: %s", status)
			}
		})
	}
}
