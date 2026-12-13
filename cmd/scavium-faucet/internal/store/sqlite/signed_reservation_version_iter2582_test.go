package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// Iter2582: both upgrade and downgrade are forbidden at the database layer,
// even for direct SQL writers bypassing the repository API. A rejected UPDATE
// must leave the original version intact and not poison subsequent writes.
func TestReservationVersion2582ImmutableBothDirections(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct {
		id               string
		initial, changed int
	}{
		{"legacy-2582", 0, 1}, {"versioned-2582", 1, 0},
	} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES (?,'0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`, tc.id, tc.initial)
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.db.ExecContext(ctx, `UPDATE requests SET signed_payout_reservation_version=? WHERE id=?`, tc.changed, tc.id)
		if err == nil || !strings.Contains(err.Error(), "signed payout reservation version is immutable") {
			t.Fatalf("%s: expected immutable version rejection, got %v", tc.id, err)
		}
		var got int
		if err := s.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, tc.id).Scan(&got); err != nil || got != tc.initial {
			t.Fatalf("%s: version after rejection %d %v", tc.id, got, err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at='2026-01-02T00:00:00Z' WHERE id=?`, tc.id); err != nil {
			t.Fatalf("%s: unrelated update blocked: %v", tc.id, err)
		}
	}
}

// Iter2583: migration tracking and trigger enforcement must survive closing
// and reopening the database. A second store connection must not bypass the
// invariant established by the first process.
func TestReservationVersion2583TriggerSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reservation-version.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES ('persist-2583','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	_, err = s2.db.ExecContext(ctx, `UPDATE requests SET signed_payout_reservation_version=0 WHERE id='persist-2583'`)
	if err == nil || !strings.Contains(err.Error(), "signed payout reservation version is immutable") {
		t.Fatalf("reopened store bypassed immutable version: %v", err)
	}
	var migrations int
	if err := s2.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name='021_signed_reservation_version_immutable.sql'`).Scan(&migrations); err != nil || migrations != 1 {
		t.Fatalf("migration ledger after reopen: %d %v", migrations, err)
	}
}
