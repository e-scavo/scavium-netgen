//go:build linux

package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLiveSenderLock583DirectoryAliasContends(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	first, err := acquireLiveSenderLock582(filepath.Join(real, "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := acquireLiveSenderLock582(filepath.Join(alias, "db.sqlite")); err == nil {
		second.Close()
		t.Fatal("directory alias bypassed live lock")
	}
}
func TestLiveSenderLock584DatabaseAliasContends(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, "real.sqlite")
	if err := os.WriteFile(db, nil, 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias.sqlite")
	if err := os.Symlink(db, alias); err != nil {
		t.Fatal(err)
	}
	first, err := acquireLiveSenderLock582(db)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := acquireLiveSenderLock582(alias); err == nil {
		second.Close()
		t.Fatal("database alias bypassed live lock")
	}
}
func TestLiveSenderLock585RejectsURIAndSymlinkedLock(t *testing.T) {
	for _, path := range []string{":memory:", "file:db.sqlite?mode=memory", "file:/tmp/db.sqlite?cache=shared"} {
		if lock, err := acquireLiveSenderLock582(path); err == nil {
			lock.Close()
			t.Fatalf("accepted SQLite URI %q", path)
		}
	}
	root := t.TempDir()
	db := filepath.Join(root, "db.sqlite")
	if err := os.Symlink(filepath.Join(root, "other"), db+".sender.lock"); err != nil {
		t.Fatal(err)
	}
	if lock, err := acquireLiveSenderLock582(db); err == nil {
		lock.Close()
		t.Fatal("accepted symlink lock file")
	}
}
