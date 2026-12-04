package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration6181CompatibleNumericDefaultsDuringPartialRepair(t *testing.T) {
	for _, tc := range []struct{ name, decl string }{
		{"null", "version INTEGER DEFAULT NULL"},
		{"signed-plus", "version INTEGER DEFAULT +12"},
		{"decimal", "version REAL DEFAULT 1.25"},
		{"signed-decimal", "version REAL DEFAULT -1.25"},
		{"fractional", "version REAL DEFAULT .5"},
		{"scientific", "version REAL DEFAULT 1e-2"},
		{"hexadecimal", "version INTEGER DEFAULT 0x2A"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "numbers.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err = s.db.ExecContext(ctx, "CREATE TABLE numeric_defaults_6181 ("+tc.decl+")"); err != nil {
				t.Fatal(err)
			}
			if err = s.applyMigration(ctx, "fixture_6181_"+tc.name+".sql", "ALTER TABLE numeric_defaults_6181 ADD COLUMN "+tc.decl+";"); err != nil {
				t.Fatalf("identical default should repair: %v", err)
			}
		})
	}
}

func TestMigration6181DifferentNumericDefaultFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "drift.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, "CREATE TABLE numeric_defaults_6181 (version REAL DEFAULT 1.25)"); err != nil {
		t.Fatal(err)
	}
	if err = s.applyMigration(ctx, "fixture_6181_drift.sql", "ALTER TABLE numeric_defaults_6181 ADD COLUMN version REAL DEFAULT 1.50;"); err == nil {
		t.Fatal("numeric default mismatch incorrectly accepted")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name='fixture_6181_drift.sql'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("drift migration marker committed count=%d err=%v", count, err)
	}
}
