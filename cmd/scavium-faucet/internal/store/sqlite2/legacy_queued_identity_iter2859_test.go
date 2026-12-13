package sqlite

import (
	"context"
	"strings"
	"testing"
)

// A queued BLOB identifier can be coerced by database/sql into a string.
// Reservation must reject the whole inventory before selecting an eligible
// payout, including malformed rows that are deferred to a future retry.
func TestLegacy2859QueuedIdentityStorageFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, id string
		blob     bool
	}{
		{"blob", "deferred-2859", true},
		{"leading_space", " deferred-2859", false},
		{"trailing_tab", "deferred-2859\t", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at) VALUES('eligible-2859','0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			idExpr := "?"
			if tc.blob {
				idExpr = "CAST(? AS BLOB)"
			}
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,next_attempt_at) VALUES(`+idExpr+`,'0x1234567890123456789012345678901234567890','1','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','2099-01-01T00:00:00Z')`, tc.id)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "queued chronology") {
				t.Fatalf("accepted malformed identity: %v", err)
			}
			var sending int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
				t.Fatalf("partial reservation: %d, %v", sending, err)
			}
		})
	}
}
