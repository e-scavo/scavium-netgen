//go:build linux

package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiveDatabaseHardlink604Rejected(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "original.sqlite")
	alias := filepath.Join(root, "alias.sqlite")
	if err := os.WriteFile(original, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(original, alias); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{original, alias} {
		if lock, err := acquireLiveSenderLock582(path); err == nil {
			lock.Close()
			t.Fatalf("hardlinked database %q bypassed exclusive lock", path)
		} else if !strings.Contains(err.Error(), "hardlink") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
}

func TestLiveDatabaseSingleLink606Allowed(t *testing.T) {
	db := filepath.Join(t.TempDir(), "single.sqlite")
	if err := os.WriteFile(db, nil, 0600); err != nil {
		t.Fatal(err)
	}
	lock, err := acquireLiveSenderLock582(db)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := lock.VerifyLiveLockPath601(); err != nil {
		t.Fatal(err)
	}
}

func TestLiveDatabaseNonRegular606Rejected(t *testing.T) {
	db := filepath.Join(t.TempDir(), "directory.sqlite")
	if err := os.Mkdir(db, 0700); err != nil {
		t.Fatal(err)
	}
	if lock, err := acquireLiveSenderLock582(db); err == nil {
		lock.Close()
		t.Fatal("accepted directory as live SQLite database")
	}
}
