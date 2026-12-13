package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// The nonce ledger must remain append-only independently of SQLite connection
// flags and the SQL conflict-resolution form used by a second process.
func TestExtraordinary5406IndependentConnectionsAndUpsert(t *testing.T) {
	path := filepath.Join(t.TempDir(), "receipt.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	ctx := context.Background()
	initial := `INSERT INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES (?,?,?,?,?,?,?,?)`
	fields := []any{"nonce5406", "digest-original", "token5406", "reviewer", "original", "result", "31337", "2026-01-01T00:00:00Z"}
	if _, err := s.db.ExecContext(ctx, initial, fields...); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	for _, recursive := range []string{"OFF", "ON"} {
		t.Run("recursive-"+recursive, func(t *testing.T) {
			if _, err := other.ExecContext(ctx, "PRAGMA recursive_triggers="+recursive); err != nil {
				t.Fatal(err)
			}
			replacements := []string{
				`INSERT OR REPLACE INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES (?,?,?,?,?,?,?,?)`,
				`REPLACE INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES (?,?,?,?,?,?,?,?)`,
				`INSERT INTO admin_extraordinary_token_revocations(nonce,approval_digest,token_id,actor,signed_version,result_version,chain_id,created_at) VALUES (?,?,?,?,?,?,?,?) ON CONFLICT(nonce) DO UPDATE SET approval_digest=excluded.approval_digest`,
			}
			for _, query := range replacements {
				values := append([]any(nil), fields...)
				values[1] = "forged"
				if _, err := other.ExecContext(ctx, query, values...); err == nil {
					t.Errorf("overwrite allowed by %s", strings.Split(query, " ")[0])
				}
			}
			var digest string
			if err := other.QueryRowContext(ctx, "SELECT approval_digest FROM admin_extraordinary_token_revocations WHERE nonce=?", "nonce5406").Scan(&digest); err != nil {
				t.Fatal(err)
			}
			if digest != "digest-original" {
				t.Fatalf("receipt altered: %q", digest)
			}
		})
	}
	// New nonces must still be recorded normally after migrations.
	fields[0] = "fresh5406"
	if _, err := other.ExecContext(ctx, initial, fields...); err != nil {
		t.Fatalf("new nonce incorrectly rejected: %v", err)
	}
}
