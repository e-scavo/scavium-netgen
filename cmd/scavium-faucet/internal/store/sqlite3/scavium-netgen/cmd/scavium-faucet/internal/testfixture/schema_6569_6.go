// Package testfixture prepares independent SQLite files for tests that require
// the current empty schema, rather than exercising the migration itself.
// It is imported only by test source; production opens remain sqlite.Open.
package testfixture

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/migrations"
)

var schemaOnce6569_6 sync.Once
var schemaImage6569_6 []byte
var schemaError6569_6 error
var schemaBuildCount6569_6 atomic.Uint64

// Seed writes the migrated empty schema to an absent, absolute filesystem path.
// Each destination is a new file, never a hardlink or an open shared database.
// The path is literal: callers of raw database/sql may use '?' or '#' filenames
// and retain their own correctly escaped DSN. Existing paths are never replaced.
// Use a path owned by t.TempDir; migration/first-open tests must not use Seed.
func Seed(t testing.TB, path string) error {
	t.Helper()
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.ContainsRune(path, '\x00') {
		return errors.New("test fixture requires an absolute, clean filesystem path")
	}
	parent, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("test fixture parent: %w", err)
	}
	if !parent.IsDir() || parent.Mode()&os.ModeSymlink != 0 {
		return errors.New("test fixture parent must be an existing real directory")
	}
	if _, err = os.Lstat(path); err == nil {
		return fmt.Errorf("test fixture destination already exists: %w", os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("test fixture destination: %w", err)
	}
	schemaOnce6569_6.Do(func() {
		schemaBuildCount6569_6.Add(1)
		schemaImage6569_6, schemaError6569_6 = buildSchema6569_6()
	})
	if schemaError6569_6 != nil {
		return fmt.Errorf("prepare test schema: %w", schemaError6569_6)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create independent test fixture: %w", err)
	}
	complete := false
	defer func() {
		_ = f.Close()
		if !complete {
			_ = os.Remove(path)
		}
	}()
	n, err := f.Write(schemaImage6569_6)
	if err != nil {
		return fmt.Errorf("write test fixture: %w", err)
	}
	if n != len(schemaImage6569_6) {
		return io.ErrShortWrite
	}
	if err = f.Sync(); err != nil {
		return fmt.Errorf("sync test fixture: %w", err)
	}
	if err = f.Close(); err != nil {
		return fmt.Errorf("close test fixture: %w", err)
	}
	complete = true
	return nil
}

// Open seeds a new test file and uses the unchanged production opening path.
// The caller owns the returned store, just as with sqlite.Open. Reopening or
// opening a second handle must call sqlite.Open directly, without reseeding.
func Open(t testing.TB, path string) (*sqlite.Store, error) {
	t.Helper()
	if strings.Contains(path, "?") {
		return nil, errors.New("test fixture Open accepts a filesystem path without SQLite query parameters; use Seed for a literal '?' filename")
	}
	if err := Seed(t, path); err != nil {
		return nil, err
	}
	return sqlite.Open(path)
}

func buildSchema6569_6() ([]byte, error) {
	dir, err := os.MkdirTemp("", "scavium-test-schema-6569.6-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "schema.sqlite")
	// Build the template with the production migration path and durability too.
	// Only repetition is removed; no relaxed pragma reaches the fixture stores.
	store, err := sqlite.Open(path)
	if err != nil {
		return nil, err
	}
	if err := store.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	closed := false
	defer func() {
		if !closed {
			_ = db.Close()
		}
	}()
	ctx := context.Background()
	var busy, frames, checkpointed int
	if err := db.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &frames, &checkpointed); err != nil {
		return nil, err
	}
	if busy != 0 || frames != 0 || checkpointed != 0 {
		return nil, fmt.Errorf("template checkpoint incomplete: busy=%d frames=%d checkpointed=%d", busy, frames, checkpointed)
	}
	// Raw sql.Open fixtures historically start in DELETE mode. Keep the image
	// standalone and let sqlite.Open apply its real WAL setting when requested.
	var journal string
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode=DELETE").Scan(&journal); err != nil {
		return nil, err
	}
	if journal != "delete" {
		return nil, fmt.Errorf("template journal mode=%q, expected delete", journal)
	}
	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil {
		return nil, err
	}
	if integrity != "ok" {
		return nil, fmt.Errorf("template integrity: %s", integrity)
	}
	entries, err := fs.ReadDir(migrations.FS, ".")
	if err != nil {
		return nil, err
	}
	var recorded int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&recorded); err != nil {
		return nil, err
	}
	expected := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			expected++
		}
	}
	if recorded != expected {
		return nil, fmt.Errorf("template migration count=%d, expected=%d", recorded, expected)
	}
	if err := db.Close(); err != nil {
		return nil, err
	}
	closed = true
	if wal, err := os.Stat(path + "-wal"); err == nil && wal.Size() != 0 {
		return nil, errors.New("template has nonempty WAL after close")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return os.ReadFile(path)
}
