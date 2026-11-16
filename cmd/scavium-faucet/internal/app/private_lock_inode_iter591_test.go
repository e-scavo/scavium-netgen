//go:build linux

package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateLockInode591RejectsHardlinkAndMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sender.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := validatePrivateLockInode589(f); err != nil {
		t.Fatalf("valid lock rejected: %v", err)
	}
	alias := filepath.Join(dir, "alias.lock")
	if err := os.Link(path, alias); err != nil {
		t.Fatal(err)
	}
	if err := validatePrivateLockInode589(f); err == nil {
		t.Fatal("hardlinked lock accepted")
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if err := validatePrivateLockInode589(f); err == nil {
		t.Fatal("world-readable lock accepted")
	}
}

func TestSignerIdentityLock591RejectsHardlink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	lock, err := acquireSignerIdentityLock588(31337, signerKey588)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	dir := filepath.Join(home, ".scavium-faucet-sender-locks")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("lock directory: %v %v", entries, err)
	}
	alias := filepath.Join(dir, "another-name.lock")
	if err := os.Link(filepath.Join(dir, entries[0].Name()), alias); err != nil {
		t.Fatal(err)
	}
	if _, err := acquireSignerIdentityLock588(31337, signerKey588); err == nil {
		t.Fatal("hardlinked signer lock accepted")
	}
}

func TestDatabaseLock591RejectsHardlink(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "faucet.db")
	lock, err := acquireLiveSenderLock582(db)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := os.Link(db+".sender.lock", filepath.Join(dir, "alias.lock")); err != nil {
		t.Fatal(err)
	}
	if _, err := acquireLiveSenderLock582(db); err == nil {
		t.Fatal("hardlinked database lock accepted")
	}
}
