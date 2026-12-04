package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration6166QuotedDefaultContainingSpacesDoesNotBreakValidRepair(t *testing.T) {
	for _, tc := range []struct{ name, defaultSQL string }{
		{"spaced-text", `'hello world'`},
		{"check-looking-literal", `'hello CHECK (version IN (0,1)) world'`},
		{"escaped-quote", `'it''s safe'`},
		{"negative-integer", `-12`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "default.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			colType := "TEXT"
			if tc.name == "negative-integer" {
				colType = "INTEGER"
			}
			decl := "version " + colType + " NOT NULL DEFAULT " + tc.defaultSQL
			if _, err = s.db.ExecContext(ctx, "CREATE TABLE default_guard_6166 ("+decl+")"); err != nil {
				t.Fatal(err)
			}
			if err = s.applyMigration(ctx, "fixture_6166_"+tc.name+".sql", "ALTER TABLE default_guard_6166 ADD COLUMN "+decl+";"); err != nil {
				t.Fatalf("valid compatible DEFAULT should repair: %v", err)
			}
		})
	}
}

func TestMigration6166QuotedDEFAULTCannotSpoofRealCHECK(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "spoof.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	decl := `version TEXT NOT NULL DEFAULT 'text CHECK (version IN (0,1))'`
	if _, err = s.db.ExecContext(ctx, "CREATE TABLE default_guard_6166 ("+decl+")"); err != nil {
		t.Fatal(err)
	}
	stmt := `ALTER TABLE default_guard_6166 ADD COLUMN version TEXT NOT NULL DEFAULT 'text CHECK (version IN (0,1))' CHECK (length(version)>0);`
	if err = s.applyMigration(ctx, "fixture_6166_spoof.sql", stmt); err == nil {
		t.Fatal("CHECK absent in real column but contained in DEFAULT was accepted")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name='fixture_6166_spoof.sql'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("spoof recorded migration marker: %d / %v", n, err)
	}
}

func TestMigration6166QuotedDEFAULTWithRealCHECKReplays(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "with-check.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	decl := `version TEXT NOT NULL DEFAULT 'text CHECK (version IN (0,1))' CHECK (length(version)>0)`
	if _, err = s.db.ExecContext(ctx, "CREATE TABLE default_guard_6166 ("+decl+")"); err != nil {
		t.Fatal(err)
	}
	if err = s.applyMigration(ctx, "fixture_6166_with_check.sql", "ALTER TABLE default_guard_6166 ADD COLUMN "+decl+";"); err != nil {
		t.Fatalf("matching column CHECK and quoted default rejected: %v", err)
	}
}
