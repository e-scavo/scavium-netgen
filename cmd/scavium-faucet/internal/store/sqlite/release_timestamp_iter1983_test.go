package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter1983: direct release must enforce the same durable UTC representation
// and SQLite storage classes as recovery inventory, even if no inventory
// call was made. Corrupt evidence must remain in sending state.
func TestReleaseUnsent1983RejectsNoncanonicalOrBlobChronology(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"offset", `UPDATE requests SET updated_at='2026-01-02T01:00:00+01:00' WHERE id='release-1983'`},
		{"blob", `UPDATE requests SET created_at=CAST('2026-01-01T00:00:00Z' AS BLOB) WHERE id='release-1983'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('release-1983','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, tc.sql); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "release-1983"); err == nil || !strings.Contains(err.Error(), "sending") {
				t.Fatalf("corrupt chronology released: %v", err)
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='release-1983'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("unexpected status %q", status)
			}
			if _, err = s.db.ExecContext(ctx, `UPDATE requests SET created_at='2026-01-01T00:00:00Z',updated_at='2026-01-02T00:00:00Z' WHERE id='release-1983'`); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "release-1983"); err != nil {
				t.Fatalf("repaired release: %v", err)
			}
		})
	}
}
