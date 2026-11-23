package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestSendingExit1988RejectsBlobIdentityAndReason(t *testing.T) {
	for _, tc := range []struct{ name, update string }{
		{"blob-id", `id=CAST('storage-1988' AS BLOB)`},
		{"blob-reason", `reason=CAST('retry' AS BLOB)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('storage-1988','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET `+tc.update+` WHERE CAST(id AS TEXT)='storage-1988'`)
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "blob-id" { // BLOB keys do not match TEXT parameters: the transition must fail closed.
				if err = s.ReleaseUnsentClaim(ctx, "storage-1988"); err == nil {
					t.Fatal("release accepted blob id")
				}
				if err = s.Fail(ctx, "storage-1988", "retry", 3); err == nil {
					t.Fatal("fail accepted blob id")
				}
			} else {
				if err = s.ReleaseUnsentClaim(ctx, "storage-1988"); err == nil || !strings.Contains(err.Error(), "evidence") {
					t.Fatalf("release accepted blob reason: %v", err)
				}
				if err = s.Fail(ctx, "storage-1988", "retry", 3); err == nil || !strings.Contains(err.Error(), "evidence") {
					t.Fatalf("fail accepted blob reason: %v", err)
				}
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE CAST(id AS TEXT)='storage-1988'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("mutated corrupted reservation: %s", status)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET id='storage-1988',reason='' WHERE CAST(id AS TEXT)='storage-1988'`)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "storage-1988"); err != nil {
				t.Fatalf("repaired release: %v", err)
			}
		})
	}
}
