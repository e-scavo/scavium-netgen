package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A migration marker plus a physical abuse_signals table is insufficient:
// accidentally removed/replaced indexes must not silently pass preflight.
func TestMaintenance6201PreflightRejectsIPIndexDrift(t *testing.T) {
	for _, tc := range []struct{ name, replacement string }{
		{"dropped", ""},
		{"wrong_column", "CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(fingerprint)"},
		{"partial", "CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(remote_ip) WHERE remote_ip <> ''"},
		{"unique", "CREATE UNIQUE INDEX idx_abuse_signals_remote_ip ON abuse_signals(remote_ip)"},
		{"two_keys", "CREATE INDEX idx_abuse_signals_remote_ip ON abuse_signals(remote_ip,kind)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "drift.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_abuse_signals_remote_ip`); err != nil {
				t.Fatal(err)
			}
			if tc.replacement != "" {
				if _, err := s.db.ExecContext(ctx, tc.replacement); err != nil {
					t.Fatal(err)
				}
			}
			if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatal("altered or missing abuse IP lookup index certified as safe")
			}
		})
	}
}

func TestMaintenance6201PreflightAcceptsEquivalentIPIndexSpelling(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "equivalent.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_abuse_signals_remote_ip`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, fmt.Sprintf(`CREATE INDEX "%s" ON "abuse_signals" ( "remote_ip" )`, "idx_abuse_signals_remote_ip")); err != nil {
		t.Fatal(err)
	}
	if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		t.Fatalf("equivalent index rejected: %v", err)
	}
}

func TestMaintenance6201PreflightRejectsMissingKindColumn(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "kind-missing.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// Dropping the index is necessary before SQLite allows removal of a column.
	if _, err := s.db.ExecContext(ctx, `DROP INDEX idx_abuse_signals_kind`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE abuse_signals DROP COLUMN kind`); err != nil {
		if strings.Contains(err.Error(), "cannot drop") {
			t.Skipf("SQLite does not support requested DROP COLUMN: %v", err)
		}
		t.Fatal(err)
	}
	if err := VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
		t.Fatal("preflight certified target table missing signal kind")
	}
}
