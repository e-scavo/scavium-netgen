package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A partially applied migration may have a column already, but its existence
// does not prove that the declared type/default/NOT NULL matches the new DDL.
func TestMigration6119WrongExistingColumnCannotBeMarkedApplied(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct{ name, declaration string }{
		{"wrong-type", "origin_kind INTEGER NOT NULL DEFAULT 0"},
		{"wrong-nullability", "origin_kind TEXT DEFAULT ''"},
		{"wrong-default", "origin_kind TEXT NOT NULL DEFAULT 'forged'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := Open(filepath.Join(t.TempDir(), "drift.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err := s.db.ExecContext(ctx, "CREATE TABLE duplicate_guard_6119(id INTEGER PRIMARY KEY, "+tc.declaration+")"); err != nil {
				t.Fatal(err)
			}
			const marker = "fixture_6119_preapplied.sql"
			if err := s.applyMigration(ctx, marker, "ALTER TABLE duplicate_guard_6119 ADD COLUMN origin_kind TEXT NOT NULL DEFAULT ''; "); err == nil {
				t.Fatal("wrongly shaped existing column recorded as a successful migration")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name=?", marker).Scan(&n); err != nil || n != 0 {
				t.Fatalf("bad migration marker persisted %d / %v", n, err)
			}
		})
	}
}

func TestMigration6120MatchingPreexistingColumnStillRepairsMarker(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "repair.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, "CREATE TABLE duplicate_guard_6120(origin_kind TEXT NOT NULL DEFAULT '')"); err != nil {
		t.Fatal(err)
	}
	const marker = "fixture_6120_partial.sql"
	if err := s.applyMigration(ctx, marker, "ALTER TABLE duplicate_guard_6120 ADD COLUMN origin_kind TEXT NOT NULL DEFAULT ''; "); err != nil {
		t.Fatalf("legitimate partial migration was rejected: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name=?", marker).Scan(&n); err != nil || n != 1 {
		t.Fatalf("valid repair not recorded %d / %v", n, err)
	}
}

// The CHECK constraint for a reservation version is part of the authority
// boundary, not just decoration. Existing type/default alone is insufficient.
func TestMigration6124ExistingColumnWithoutCheckDoesNotRepair(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "check.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE duplicate_guard_6124(version INTEGER NOT NULL DEFAULT 0)`); err != nil {
		t.Fatal(err)
	}
	const marker = "fixture_6124_missing_check.sql"
	const stmt = `ALTER TABLE duplicate_guard_6124 ADD COLUMN version INTEGER NOT NULL DEFAULT 0 CHECK (version IN (0,1));`
	if err := s.applyMigration(ctx, marker, stmt); err == nil {
		t.Fatal("CHECK-less partial migration was silently accepted")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name=?", marker).Scan(&n); err != nil || n != 0 {
		t.Fatalf("CHECK-less migration committed marker: n=%d err=%v", n, err)
	}
}

func TestMigration6125MatchingCheckAllowsPartialUpgrade(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "matching-check.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE duplicate_guard_6125(version INTEGER NOT NULL DEFAULT 0 CHECK (version IN (0,1)))`); err != nil {
		t.Fatal(err)
	}
	if err := s.applyMigration(ctx, "fixture_6125_matching_check.sql", `ALTER TABLE duplicate_guard_6125 ADD COLUMN version INTEGER NOT NULL DEFAULT 0 CHECK (version IN (0,1));`); err != nil {
		t.Fatal(err)
	}
}
