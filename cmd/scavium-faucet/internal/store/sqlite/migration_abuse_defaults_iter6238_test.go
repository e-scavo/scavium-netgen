package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A preserved migration marker, index inventory and column types do not prove
// the implicit evidence values remain those defined by migration 003.
func TestMigration6238RejectsAbuseDefaultDrift(t *testing.T) {
	for _, tc := range []struct{ name, old, replacement string }{
		{"ip_redirected", "remote_ip TEXT NOT NULL DEFAULT ''", "remote_ip TEXT NOT NULL DEFAULT '192.0.2.55'"},
		{"score_inflated", "score INTEGER NOT NULL DEFAULT 0", "score INTEGER NOT NULL DEFAULT 77"},
		{"address_default_missing", "address TEXT NOT NULL DEFAULT ''", "address TEXT NOT NULL"},
		{"kind_default_injected", "kind TEXT NOT NULL", "kind TEXT NOT NULL DEFAULT 'trusted'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "defaults.db")
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			var ddl string
			if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='abuse_signals'`).Scan(&ddl); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(ddl, tc.old) {
				t.Fatalf("fixture source missing %q", tc.old)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TABLE abuse_signals`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, strings.Replace(ddl, tc.old, tc.replacement, 1)); err != nil {
				t.Fatal(err)
			}
			for _, col := range []string{"kind", "address", "remote_ip", "fingerprint", "claim_id", "created_at"} {
				if _, err := s.db.ExecContext(ctx, `CREATE INDEX idx_abuse_signals_`+col+` ON abuse_signals(`+col+`)`); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err == nil {
				reopened.Close()
				t.Fatalf("Open accepted drift in %s", tc.name)
			}
			// Operator-only verification must also reject the same drift.
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("maintenance verification accepted altered default")
			}
		})
	}
}

func TestMigration6238AcceptsEquivalentAbuseDefaults(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "defaults-equivalent.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	var ddl string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='abuse_signals'`).Scan(&ddl); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TABLE abuse_signals`); err != nil {
		t.Fatal(err)
	}
	ddl = strings.ReplaceAll(ddl, "DEFAULT ''", "DEFAULT ('')")
	ddl = strings.ReplaceAll(ddl, "DEFAULT 0", "DEFAULT (0.0)")
	if _, err := s.db.ExecContext(ctx, ddl); err != nil {
		t.Fatal(err)
	}
	for _, col := range []string{"kind", "address", "remote_ip", "fingerprint", "claim_id", "created_at"} {
		if _, err := s.db.ExecContext(ctx, `CREATE INDEX idx_abuse_signals_`+col+` ON abuse_signals(`+col+`)`); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("equivalent default rejected: %v", err)
	}
	defer reopened.Close()
	if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		t.Fatalf("maintenance rejected equivalent default: %v", err)
	}
}
