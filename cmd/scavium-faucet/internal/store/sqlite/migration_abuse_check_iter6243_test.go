package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigration6243RejectsUnexpectedAbuseCHECK(t *testing.T) {
	for _, tc := range []struct{ name, old, replacement string }{
		{"table_check", "\n)", ", CHECK (score >= 77)\n)"},
		{"column_check", "kind TEXT NOT NULL", "kind TEXT NOT NULL CHECK(kind='captcha_failed')"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "check.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			var ddl string
			if err = s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='abuse_signals'`).Scan(&ddl); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(ddl, tc.old) {
				t.Fatalf("fixture source missing %q in %q", tc.old, ddl)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TABLE abuse_signals`); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, strings.Replace(ddl, tc.old, tc.replacement, 1)); err != nil {
				t.Fatal(err)
			}
			for _, col := range []string{"kind", "address", "remote_ip", "fingerprint", "claim_id", "created_at"} {
				if _, err = s.db.ExecContext(ctx, `CREATE INDEX idx_abuse_signals_`+col+` ON abuse_signals(`+col+`)`); err != nil {
					t.Fatal(err)
				}
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			reloaded, err := Open(path)
			if err == nil {
				reloaded.Close()
				t.Fatal("production Open accepted hidden CHECK restriction")
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("maintenance accepted hidden CHECK restriction")
			}
		})
	}
}

func TestMigration6243IgnoresCHECKInCommentAndLiteral(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "check-equivalent.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `ALTER TABLE abuse_signals ADD COLUMN analysis TEXT DEFAULT 'CHECK(score >= 100)'`); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatalf("literal containing CHECK incorrectly blocked: %v", err)
	}
	defer s.Close()
	if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		t.Fatalf("maintenance rejected equivalent schema: %v", err)
	}
}
