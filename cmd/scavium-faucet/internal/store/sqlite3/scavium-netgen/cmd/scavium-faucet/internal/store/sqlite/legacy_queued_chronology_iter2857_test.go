package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2857: a malformed deferred queue row must fence the whole economic
// reservation, including when another claim would otherwise be eligible.
func TestLegacy2857QueuedChronologyStorageFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, column, value string
		blob                bool
	}{
		{"blob_created", "created_at", "2026-01-01T00:00:00Z", true},
		{"blob_updated", "updated_at", "2026-01-01T00:00:00Z", true},
		{"blob_retry", "next_attempt_at", "2099-01-01T00:00:00Z", true},
		{"noncanonical_created", "created_at", "2026-01-01T00:00:00+00:00", false},
		{"invalid_retry", "next_attempt_at", "not-a-date", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"eligible-2857", "deferred-2857"} {
				_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at) VALUES(?, '0x1234567890123456789012345678901234567890', '1', 'native', 'queued', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`, id)
				if err != nil {
					t.Fatal(err)
				}
			}
			// Column is a fixed test literal, never untrusted input.
			expr := "?"
			if tc.blob {
				expr = "CAST(? AS BLOB)"
			}
			_, err = s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+" = "+expr+" WHERE id='deferred-2857'", tc.value)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "queued") {
				t.Fatalf("dequeue accepted malformed queued chronology: %v", err)
			}
			var sending int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
				t.Fatalf("partial reservation: sending=%d err=%v", sending, err)
			}
		})
	}
}

// Iter2858: strict inventory inspection must not starve an eligible request
// merely because another correctly encoded retry is scheduled in the future.
func TestLegacy2858CanonicalDeferredChronologyAllowsEligibleReservation(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"eligible-2858", "deferred-2858"} {
		_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at) VALUES(?, '0x1234567890123456789012345678901234567890', '1', 'native', 'queued', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`, id)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at='2099-01-01T00:00:00Z' WHERE id='deferred-2858'`)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 1 || claims[0].ID != "eligible-2858" {
		t.Fatalf("unexpected reservation: %+v", claims)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='deferred-2858'`).Scan(&status); err != nil || status != "queued" {
		t.Fatalf("deferred claim mutated: %q %v", status, err)
	}
}
