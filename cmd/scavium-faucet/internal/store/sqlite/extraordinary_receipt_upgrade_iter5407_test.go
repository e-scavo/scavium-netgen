package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// Databases created before migration 068 already contain consumed nonces.
// Installing the guard must preserve them while closing the REPLACE bypass.
func TestExtraordinary5407UpgradeExistingReceipt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "previous-migration.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	insert := `INSERT INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES ('historical5407','immutable-historical','token5407','reviewer','v1','v2','31337','2026-01-01T00:00:00Z')`
	if _, err := s.db.ExecContext(ctx, insert); err != nil {
		t.Fatal(err)
	}
	// Deliberately reconstruct the immediately previous migration state.
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER extraordinary_revocation_immutable_nonce_replacement`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='068_extraordinary_revocation_receipt_immutable_replace.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	upgraded, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	outsider, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer outsider.Close()
	if _, err := outsider.ExecContext(ctx, `INSERT OR REPLACE INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES ('historical5407','forged','token5407','forger','v1','v2','31337','2026-01-01T00:00:00Z')`); err == nil {
		t.Fatal("migration did not protect old receipt")
	}
	var digest string
	if err := outsider.QueryRowContext(ctx, "SELECT approval_digest FROM admin_extraordinary_token_revocations WHERE nonce='historical5407'").Scan(&digest); err != nil {
		t.Fatal(err)
	}
	if digest != "immutable-historical" {
		t.Fatalf("historical receipt changed to %q", digest)
	}
	var count int
	if err := outsider.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name='068_extraordinary_revocation_receipt_immutable_replace.sql'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("migration record: count=%d err=%v", count, err)
	}
}
