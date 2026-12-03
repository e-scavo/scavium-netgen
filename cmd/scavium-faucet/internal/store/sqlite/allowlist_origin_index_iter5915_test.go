package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllowlist5915OriginalKeyedReceiptUsesIndexedLookup(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	rows, err := s.db.QueryContext(context.Background(), `EXPLAIN QUERY PLAN SELECT actor FROM admin_allowlist_request_results
  WHERE campaign_id=? AND address=? AND created_at=? AND state_generation=?`,
		"allow5915", "0x0000000000000000000000000000000000005915", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(detail, "SEARCH admin_allowlist_request_results") && strings.Contains(detail, "idx_admin_allowlist_receipt_origin_5915") {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("original keyed allowlist receipt lookup is not indexed")
	}
}

// Reapply only the new index to an existing SQLite file with an immutable
// historical receipt, leaving all older migrations and data untouched.
func TestAllowlist5916OriginIndexMigrationUpgradesExistingDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "existing5916.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	const created = "2026-01-01T10:00:00Z"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO admin_allowlist_request_results(actor,request_key,request_hash,campaign_id,address,note,created_at,state_generation)
  VALUES('operator','legacy5916','hash','old5916','0x0000000000000000000000000000000000005916','legacy',?,?)`, created, created); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP INDEX idx_admin_allowlist_receipt_origin_5915`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='070_admin_allowlist_receipt_origin_index.sql'`); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("upgrade migration 070: %v", err)
	}
	defer s.Close()
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_allowlist_request_results
  WHERE request_key='legacy5916' AND created_at=? AND state_generation=?`, created, created).Scan(&count); err != nil || count != 1 {
		t.Fatalf("legacy receipt after index migration: count=%d err=%v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_admin_allowlist_receipt_origin_5915'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("index not restored: count=%d err=%v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name='070_admin_allowlist_receipt_origin_index.sql'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("migration not recorded: count=%d err=%v", count, err)
	}
}
