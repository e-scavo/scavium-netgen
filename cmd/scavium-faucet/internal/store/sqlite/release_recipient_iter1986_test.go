package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestSendingExit1986RejectsCorruptRecipient(t *testing.T) {
	for _, tc := range []struct{ name, expr string }{
		{"blob", `CAST('0x0000000000000000000000000000000000001234' AS BLOB)`},
		{"zero", `'0x0000000000000000000000000000000000000000'`},
		{"malformed", `'0x1234'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('recipient-1986','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET address=`+tc.expr+` WHERE id='recipient-1986'`)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "recipient-1986"); err == nil || !strings.Contains(err.Error(), "evidence") {
				t.Fatalf("release accepted invalid recipient: %v", err)
			}
			if err = s.Fail(ctx, "recipient-1986", "retry", 3); err == nil || !strings.Contains(err.Error(), "evidence") {
				t.Fatalf("fail accepted invalid recipient: %v", err)
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='recipient-1986'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("corrupt claim transitioned: %s", status)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET address='0x0000000000000000000000000000000000001234' WHERE id='recipient-1986'`)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "recipient-1986"); err != nil {
				t.Fatalf("repaired release: %v", err)
			}
		})
	}
}
