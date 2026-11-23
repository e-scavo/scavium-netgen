package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestSendingExit1984FailRejectsNoncanonicalChronology(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('fail-1984','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET updated_at='2026-01-02T01:00:00+01:00' WHERE id='fail-1984'`); err != nil {
		t.Fatal(err)
	}
	if err = s.Fail(ctx, "fail-1984", "retry", 3); err == nil || !strings.Contains(err.Error(), "chronology") {
		t.Fatalf("corrupt chronology accepted: %v", err)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='fail-1984'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("status changed: %s", status)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET updated_at='2026-01-02T00:00:00Z' WHERE id='fail-1984'`); err != nil {
		t.Fatal(err)
	}
	if err = s.Fail(ctx, "fail-1984", "retry", 3); err != nil {
		t.Fatalf("repaired fail: %v", err)
	}
}

func TestSendingExit1985RejectsMalformedRetryDeadline(t *testing.T) {
	for _, tc := range []struct{ name, expr string }{
		{"offset", `'2026-01-02T01:00:00+01:00'`},
		{"blob", `CAST('2026-01-02T00:00:00Z' AS BLOB)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('retry-1985','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=`+tc.expr+` WHERE id='retry-1985'`); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "retry-1985"); err == nil || !strings.Contains(err.Error(), "retry deadline") {
				t.Fatalf("invalid retry deadline accepted: %v", err)
			}
			if _, err = s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=NULL WHERE id='retry-1985'`); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "retry-1985"); err != nil {
				t.Fatalf("repaired retry deadline: %v", err)
			}
		})
	}
}
