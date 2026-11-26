package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2867: the unsigned sending exit must not bypass the claim identity
// encoding guarantees introduced for queued reservations in 2863-2864.
func TestSendingExit2867RejectsAmbiguousIdentity(t *testing.T) {
	for _, tc := range []struct{ name, id string }{
		{"control", "claim\n2867"},
		{"invalid-utf8", "claim\xff2867"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?, '0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, tc.id)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, tc.id); err == nil || !strings.Contains(err.Error(), "invalid sending") {
				t.Fatalf("release accepted identity: %v", err)
			}
			if err = s.Fail(ctx, tc.id, "retry", 3); err == nil {
				t.Fatal("fail accepted identity")
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, tc.id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("partial mutation: %s", status)
			}
		})
	}
}
