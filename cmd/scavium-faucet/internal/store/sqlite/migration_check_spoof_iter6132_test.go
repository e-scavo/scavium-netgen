package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// CREATE TABLE SQL is not proof of an enforced CHECK when the expected text
// occurs only inside another column's string DEFAULT or in an SQL comment.
func TestMigration6132CHECKTextInLiteralOrCommentDoesNotRepair(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"literal", `CREATE TABLE check_spoof_6132 (version INTEGER NOT NULL DEFAULT 0, note TEXT DEFAULT 'CHECK (version IN (0,1))')`},
		{"comment", "CREATE TABLE check_spoof_6132 (version INTEGER NOT NULL DEFAULT 0, -- CHECK (version IN (0,1))\n note TEXT)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "check.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err = s.db.ExecContext(ctx, tc.sql); err != nil {
				t.Fatal(err)
			}
			marker := "fixture_6132_" + tc.name + ".sql"
			if err = s.applyMigration(ctx, marker, `ALTER TABLE check_spoof_6132 ADD COLUMN version INTEGER NOT NULL DEFAULT 0 CHECK (version IN (0,1));`); err == nil {
				t.Fatal("SQL comment/literal spoofed an enforced column CHECK")
			}
			var n int
			if err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE name=?", marker).Scan(&n); err != nil || n != 0 {
				t.Fatalf("incorrect migration marker %d / %v", n, err)
			}
		})
	}
}
