package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A historical migration marker and a matching trigger name do not imply
// that the installed SQLite protection is still enforcing its condition.
func TestMigration6153LegacySecurityTriggerBodyDriftRejected(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "legacy-ddl.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, name := range []string{
		"requests_signed_reservation_version_immutable_2582",
		"signed_attempt_delete_fence_2587",
		"admin_policy_revision_audit_insert",
		"extraordinary_revocation_immutable_nonce_replacement",
	} {
		t.Run(name, func(t *testing.T) {
			var original string
			if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, name).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER "`+name+`" BEFORE INSERT ON admin_audit_logs BEGIN SELECT 1; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("rewritten guard with same name accepted or error lacks trigger identity: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, original); err != nil {
				t.Fatal(err)
			}
		})
	}
}
