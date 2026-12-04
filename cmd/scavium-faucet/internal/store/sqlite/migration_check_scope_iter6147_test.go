package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A CHECK attached to a different column (or table-wide) may constrain the
// same values but is not the column-scoped DDL promised by an ADD COLUMN
// migration. Do not silently bless a different out-of-band column shape.
func TestMigration6147CHECKOnOtherColumnCannotImpersonateColumnDDL(t *testing.T) {
	for _, tc := range []struct{ name, ddl string }{
		{"other-column", `CREATE TABLE check_scope_6147 (version INTEGER NOT NULL DEFAULT 0, shadow INTEGER CHECK (version IN (0,1)))`},
		{"table-constraint", `CREATE TABLE check_scope_6147 (version INTEGER NOT NULL DEFAULT 0, shadow INTEGER, CHECK (version IN (0,1)))`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "schema.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err = s.db.ExecContext(ctx, tc.ddl); err != nil {
				t.Fatal(err)
			}
			marker := "fixture_check_scope_6147_" + tc.name + ".sql"
			err = s.applyMigration(ctx, marker, `ALTER TABLE check_scope_6147 ADD COLUMN version INTEGER NOT NULL DEFAULT 0 CHECK (version IN (0,1));`)
			if err == nil {
				t.Fatal("column-level CHECK spoofed by constraint outside the column definition")
			}
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, marker).Scan(&count); err != nil || count != 0 {
				t.Fatalf("migration marker committed despite incompatible column CHECK, n=%d err=%v", count, err)
			}
		})
	}
}

func TestMigration6148MatchingColumnCHECKWithNestedTokensRepairs(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "schema.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `CREATE TABLE check_scope_6147 (
        "version" INTEGER NOT NULL DEFAULT 0 CHECK (((version IN (0,1)))),
        extra TEXT DEFAULT 'CHECK(version IN (0,1))'
    )`)
	if err != nil {
		t.Fatal(err)
	}
	// Parenthesization is intentionally identical in the CHECK itself;
	// the outer table/column nesting is handled by the top-level scan.
	err = s.applyMigration(ctx, "fixture_check_scope_6148.sql", `ALTER TABLE check_scope_6147 ADD COLUMN version INTEGER NOT NULL DEFAULT 0 CHECK (((version IN (0,1))));`)
	if err != nil {
		t.Fatalf("genuine column-scoped CHECK rejected: %v", err)
	}
}
