package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// Validate every enumerated historical trigger, not just the four RED
// examples. One clean DB suffices: after each malicious change the original
// DDL is restored before checking the next guard.
func TestMigration6158EveryLegacyGuardRejectsRemovalAndSameNameNoop(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "legacy-all.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	count := 0
	for _, entry := range legacySecurityTriggers6154 {
		for _, name := range entry.names {
			count++
			t.Run(name, func(t *testing.T) {
				var original string
				if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, name).Scan(&original); err != nil {
					t.Fatal(err)
				}
				drop := `DROP TRIGGER "` + name + `"`
				if _, err := s.db.ExecContext(ctx, drop); err != nil {
					t.Fatal(err)
				}
				if err := s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), name) {
					t.Errorf("missing historical trigger accepted: %v", err)
				}
				if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER "`+name+`" BEFORE INSERT ON admin_audit_logs BEGIN SELECT 1; END`); err != nil {
					t.Fatal(err)
				}
				if err := s.Migrate(ctx); err == nil || !strings.Contains(err.Error(), name) {
					t.Errorf("same-name no-op historical trigger accepted: %v", err)
				}
				if _, err := s.db.ExecContext(ctx, drop); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, original); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
	if count != 32 {
		t.Fatalf("unexpected historical guard inventory count: %d; update coverage explicitly", count)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("restored guards rejected: %v", err)
	}
}

func TestMigration6158LegacyGuardWhitespaceAndIndexMarkerReplay(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "replay.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	trigger := "signed_attempt_delete_fence_2587"
	var ddl string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='trigger' AND name=?`, trigger).Scan(&ddl); err != nil {
		t.Fatal(err)
	}
	rewritten := strings.Replace(ddl, "BEFORE DELETE", "BEFORE\n  DELETE", 1)
	if rewritten == ddl {
		t.Fatal("trigger formatting fixture failed")
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER `+trigger); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, rewritten); err != nil {
		t.Fatal(err)
	}
	for _, migration := range []string{"018_reconciliation_action_uniqueness.sql", "024_signed_journal_delete_fence.sql"} {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name=?`, migration); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("equivalent legacy DDL and marker replay rejected: %v", err)
	}
	defer reopened.Close()
	for _, migration := range []string{"018_reconciliation_action_uniqueness.sql", "024_signed_journal_delete_fence.sql"} {
		var n int
		if err := reopened.db.QueryRowContext(ctx, `SELECT count(*) FROM schema_migrations WHERE name=?`, migration).Scan(&n); err != nil || n != 1 {
			t.Fatalf("marker %s not recovered: count=%d error=%v", migration, n, err)
		}
	}
}
