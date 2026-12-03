package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A harmless formatting-only rewrite of protected SQLite DDL is not drift.
// Compare lexical SQL rather than raw sqlite_master.sql bytes.
func TestMigration6136EquivalentDDLFormattingStillOpens(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "equivalent.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const trg = "trg_signed_journal_versioned_no_replace_096"
	const index = "idx_signed_attempts_single_unresolved"
	var ddl string
	if err = s.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?", trg).Scan(&ddl); err != nil {
		t.Fatal(err)
	}
	modified := strings.Replace(ddl, "BEFORE INSERT", "BEFORE\n INSERT", 1)
	if modified == ddl {
		t.Fatal("fixture did not change trigger SQL")
	}
	if _, err = s.db.ExecContext(ctx, "DROP TRIGGER "+trg); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, modified); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT sql FROM sqlite_master WHERE type='index' AND name=?", index).Scan(&ddl); err != nil {
		t.Fatal(err)
	}
	modified = strings.Replace(ddl, " WHERE ", "\n WHERE  ", 1)
	if modified == ddl {
		t.Fatal("fixture did not change index SQL")
	}
	if _, err = s.db.ExecContext(ctx, "DROP INDEX "+index); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, modified); err != nil {
		t.Fatal(err)
	}
	if err = s.Migrate(ctx); err != nil {
		t.Fatalf("equivalent SQL rejected: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatalf("reopen rejected equivalent SQL: %v", err)
	}
	defer other.Close()
}
