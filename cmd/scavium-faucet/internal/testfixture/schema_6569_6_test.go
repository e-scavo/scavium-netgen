package testfixture

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/migrations"

	driversqlite "modernc.org/sqlite"
)

func rawFixtureDB6569_6(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestSchemaFixture6569_6ConcurrentBuildOnceAndIndependentFiles(t *testing.T) {
	const copies = 8
	dir := t.TempDir()
	paths := make([]string, copies)
	errs := make([]error, copies)
	var wg sync.WaitGroup
	for i := range paths {
		paths[i] = filepath.Join(dir, fmt.Sprintf("copy-%d.sqlite", i))
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = Seed(t, paths[i])
		}(i)
	}
	wg.Wait()
	if got := schemaBuildCount6569_6.Load(); got != 1 {
		t.Fatalf("schema builds=%d, want exactly one per process", got)
	}
	var first os.FileInfo
	for i, path := range paths {
		if errs[i] != nil {
			t.Fatalf("copy %d: %v", i, errs[i])
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = info
		} else if os.SameFile(first, info) {
			t.Fatalf("copy %d shares a file with the first fixture", i)
		}
		if _, err := os.Stat(path + "-wal"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("seed requires external WAL: %v", err)
		}
	}
	a := rawFixtureDB6569_6(t, paths[0])
	if _, err := a.Exec(`INSERT INTO config(key,value,updated_at) VALUES('fixture-isolation','A','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	for _, path := range paths[1:] {
		var count int
		if err := rawFixtureDB6569_6(t, path).QueryRow(`SELECT COUNT(*) FROM config WHERE key='fixture-isolation'`).Scan(&count); err != nil || count != 0 {
			t.Fatalf("fixture data leaked: count=%d err=%v", count, err)
		}
	}
}

func TestSchemaFixture6569_6CompleteEmptySchemaAndRawPragmas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schema.sqlite")
	if err := Seed(t, path); err != nil {
		t.Fatal(err)
	}
	db := rawFixtureDB6569_6(t, path)
	var journal string
	var synchronous, busy int
	for _, item := range []struct {
		query string
		value any
	}{{"PRAGMA journal_mode", &journal}, {"PRAGMA synchronous", &synchronous}, {"PRAGMA busy_timeout", &busy}} {
		if err := db.QueryRow(item.query).Scan(item.value); err != nil {
			t.Fatal(err)
		}
	}
	if journal != "delete" || synchronous != 2 || busy != 0 {
		t.Fatalf("raw fixture pragmas changed: journal=%s sync=%d busy=%d", journal, synchronous, busy)
	}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	var expected []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			expected = append(expected, entry.Name())
		}
	}
	sort.Strings(expected)
	rows, err := db.Query(`SELECT name FROM schema_migrations ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var actual []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		actual = append(actual, name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatal(err)
	}
	_ = rows.Close()
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("migration inventory differs: got=%v want=%v", actual, expected)
	}
	for _, table := range []string{"requests", "transactions", "signed_transaction_attempts", "wallet_challenges", "owner_campaign_funding_deposits_6562", "owner_campaign_funding_claims_6562", "claim_accounting_audit_6568", "broadcast_inflight"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatalf("template contains operational state in %s: count=%d err=%v", table, count, err)
		}
	}
}

func TestSchemaFixture6569_6ActualProductionOpenPragmasAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "production.sqlite")
	escaped := (&url.URL{Path: path}).EscapedPath()
	var connections atomic.Uint64
	// Observe the actual driver connection created by sqlite.Open, after its
	// DSN pragmas have been applied. This does not substitute a different opener.
	driversqlite.RegisterConnectionHook(func(conn driversqlite.ExecQuerierContext, dsn string) error {
		if !strings.Contains(dsn, escaped) {
			return nil
		}
		for _, item := range []struct{ query, expected string }{{"PRAGMA synchronous", "2"}, {"PRAGMA journal_mode", "wal"}, {"PRAGMA busy_timeout", "5000"}} {
			rows, err := conn.QueryContext(context.Background(), item.query, nil)
			if err != nil {
				return err
			}
			values := make([]driver.Value, 1)
			err = rows.Next(values)
			_ = rows.Close()
			if err != nil {
				return err
			}
			if got := fmt.Sprint(values[0]); got != item.expected {
				return fmt.Errorf("actual production connection %s=%s, want %s", item.query, got, item.expected)
			}
		}
		connections.Add(1)
		return nil
	})
	s, err := Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	if got := connections.Load(); got < 2 {
		t.Fatalf("actual production connection checks=%d, want initial and reopened", got)
	}
}

func TestSchemaFixture6569_6RejectsOverwriteAndUnsafePaths(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "existing.sqlite")
	before := []byte("existing bytes must remain intact")
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	if err := Seed(t, path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("existing file accepted: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatalf("existing data changed: %q %v", after, err)
	}
	for _, invalid := range []string{"", "relative.sqlite", filepath.Join(dir, "absent", "db.sqlite"), dir} {
		if err := Seed(t, invalid); err == nil {
			t.Fatalf("accepted invalid path %q", invalid)
		}
	}
	link := filepath.Join(dir, "link.sqlite")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := Seed(t, link); !errors.Is(err, os.ErrExist) {
		t.Fatalf("accepted symlink destination: %v", err)
	}
	parentLink := filepath.Join(t.TempDir(), "parent-link")
	if err := os.Symlink(dir, parentLink); err != nil {
		t.Fatal(err)
	}
	if err := Seed(t, filepath.Join(parentLink, "new.sqlite")); err == nil {
		t.Fatal("accepted symlink parent")
	}
}

func TestSchemaFixture6569_6LiteralDelimitersAndNoQueryOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "literal?query#fragment.sqlite")
	if err := Seed(t, path); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := rawFixtureDB6569_6(t, path).QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil || count == 0 {
		t.Fatalf("literal filename is not a complete schema: %d %v", count, err)
	}
	queryPath := filepath.Join(t.TempDir(), "query.sqlite") + "?_pragma=synchronous(OFF)"
	if s, err := Open(t, queryPath); err == nil {
		_ = s.Close()
		t.Fatal("Open accepted a durability override")
	}
	if _, err := os.Stat(strings.Split(queryPath, "?")[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("rejected query created a database: %v", err)
	}
}

func TestSchemaFixture6569_6PreservesProductionGuardValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corrupt.sqlite")
	if err := Seed(t, path); err != nil {
		t.Fatal(err)
	}
	db := rawFixtureDB6569_6(t, path)
	if _, err := db.Exec(`DROP TRIGGER trg_journaled_claim_identity_immutable_101`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if s, err := sqlite.Open(path); err == nil {
		_ = s.Close()
		t.Fatal("production reopen accepted a missing historical security guard")
	}
	other, err := Open(t, filepath.Join(t.TempDir(), "other.sqlite"))
	if err != nil {
		t.Fatalf("corruption contaminated template: %v", err)
	}
	_ = other.Close()
}
