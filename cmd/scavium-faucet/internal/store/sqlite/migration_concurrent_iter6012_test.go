package sqlite

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Even a caller that has already observed an unmigrated schema must not
// attempt to run DDL again when another process commits it first.
func TestMigration6012ApplyIsAtomicAndIdempotent(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	const name = "074_admin_allowlist_receipt_origin_kind.sql"
	// The existing column belongs to a migration already committed by Open.
	if err := s.applyMigration(ctx, name, "ALTER TABLE admin_allowlist_request_results ADD COLUMN receipt_kind TEXT NOT NULL DEFAULT '';"); err != nil {
		t.Fatalf("late migration candidate must be skipped after committed peer: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, name).Scan(&count); err != nil || count != 1 {
		t.Fatalf("migration marker not unique: count=%d err=%v", count, err)
	}
}

func TestMigration6013ConcurrentEntrantsAndFailedDDL(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "concurrent-migration.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const name = "999_test_concurrent_migration.sql"
	const statement = "CREATE TABLE migration_test_6013(id INTEGER PRIMARY KEY);"
	const entrants = 5
	start := make(chan struct{})
	results := make(chan error, entrants)
	var wg sync.WaitGroup
	for i := 0; i < entrants; i++ {
		db, err := sql.Open("sqlite", sqliteDSN(path))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		wg.Add(1)
		go func(db *sql.DB) {
			defer wg.Done()
			<-start
			results <- New(db).applyMigration(ctx, name, statement)
		}(db)
	}
	close(start)
	wg.Wait()
	close(results)
	for err := range results {
		if err != nil {
			t.Errorf("concurrent migration rejected committed peer: %v", err)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, name).Scan(&count); err != nil || count != 1 {
		t.Fatalf("migration marker: %d / %v", count, err)
	}
	const broken = "999_test_rollback_migration.sql"
	if err := s.applyMigration(ctx, broken, "CREATE TABLE migration_rollback_6013(id INTEGER); SELECT * FROM table_that_does_not_exist_6013;"); err == nil {
		t.Fatal("broken migration unexpectedly succeeded")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name=?`, broken).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed migration left committed marker: %d / %v", count, err)
	}
	if err := s.applyMigration(ctx, broken, "CREATE TABLE migration_rollback_6013(id INTEGER);"); err != nil {
		t.Fatalf("retry after rollback: %v", err)
	}
}

func TestMigration6014ProcessHelper(t *testing.T) {
	path := os.Getenv("SCAVIUM_MIGRATION_6014_PATH")
	if path == "" {
		return
	}
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMigration6014ConcurrentOpenUpgrade074(t *testing.T) {
	if os.Getenv("SCAVIUM_MIGRATION_6014_PATH") != "" {
		return
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "upgrade074.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `ALTER TABLE admin_allowlist_request_results DROP COLUMN receipt_kind`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM schema_migrations WHERE name='074_admin_allowlist_receipt_origin_kind.sql'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	const n = 3
	var wg sync.WaitGroup
	out := make(chan string, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestMigration6014ProcessHelper$")
			cmd.Env = append(os.Environ(), "SCAVIUM_MIGRATION_6014_PATH="+path)
			b, err := cmd.CombinedOutput()
			if err != nil {
				out <- err.Error() + ": " + string(b)
			} else {
				out <- ""
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(25 * time.Second):
		t.Fatal("parallel migration processes hung")
	}
	close(out)
	for item := range out {
		if strings.TrimSpace(item) != "" {
			t.Errorf("parallel Open: %s", item)
		}
	}
	final, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer final.Close()
	var count int
	if err := final.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name='074_admin_allowlist_receipt_origin_kind.sql'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("074 marker count %d err %v", count, err)
	}
}
