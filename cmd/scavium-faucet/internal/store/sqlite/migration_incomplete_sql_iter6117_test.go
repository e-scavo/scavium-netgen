package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A dangling block comment after one valid DDL used to be discarded and the
// partial migration wrongly committed. A failed migration must roll back both
// the DDL and the provisional schema_migrations marker.
func TestMigration6117UnterminatedBlockCommentRollsBack(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "partial.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const name = "fixture_6117_partial.sql"
	const sqlText = "CREATE TABLE migration_partial_6117(id INTEGER); /* unclosed comment;\nCREATE TABLE missing_second_6117(id INTEGER);"
	if err := s.applyMigration(context.Background(), name, sqlText); err == nil {
		t.Fatal("partial SQL was marked applied despite unfinished block comment")
	}
	for _, tc := range []struct{ query string }{
		{`SELECT COUNT(*) FROM schema_migrations WHERE name='fixture_6117_partial.sql'`},
		{`SELECT COUNT(*) FROM sqlite_master WHERE name='migration_partial_6117'`},
	} {
		var n int
		if err := s.db.QueryRow(tc.query).Scan(&n); err != nil || n != 0 {
			t.Fatalf("partially applied migration n=%d err=%v", n, err)
		}
	}
}
