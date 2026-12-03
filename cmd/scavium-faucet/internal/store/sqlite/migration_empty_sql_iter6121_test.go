package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration6121EmptyOrCommentOnlyDDLNotApplied(t *testing.T) {
	for _, sqlText := range []string{"   \n\t", "-- explanatory comment\n-- another comment;\n", "/* only block comment; */", "-- migration:single-statement\n-- only marker"} {
		s, err := Open(filepath.Join(t.TempDir(), "empty.db"))
		if err != nil {
			t.Fatal(err)
		}
		const marker = "fixture_6121_empty.sql"
		if err := s.applyMigration(context.Background(), marker, sqlText); err == nil {
			t.Errorf("empty SQL was silently marked applied: %q", sqlText)
		}
		var n int
		if err := s.db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE name=?", marker).Scan(&n); err != nil || n != 0 {
			t.Errorf("empty migration committed marker: n=%d err=%v", n, err)
		}
		_ = s.Close()
	}
}
