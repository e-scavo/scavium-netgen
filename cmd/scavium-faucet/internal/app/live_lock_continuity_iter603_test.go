//go:build linux

package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiveLockContinuity603(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "faucet.db")
	lock, err := acquireLiveSenderLock582(db)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := lock.VerifyLiveLockPath601(); err != nil {
		t.Fatalf("held lock rejected: %v", err)
	}
	if _, err := acquireLiveSenderLock582(db); err == nil {
		t.Fatal("second holder acquired live lock")
	}
	if err := os.Remove(lock.path); err != nil {
		t.Fatal(err)
	}
	if err := lock.VerifyLiveLockPath601(); err == nil || !strings.Contains(err.Error(), "replaced or removed") {
		t.Fatalf("removed lock accepted: %v", err)
	}
	// The old inode remains flocked, but a new pathname could be acquired.
	// Runtime continuity checks must detect this unsafe condition.
	replacement, err := acquireLiveSenderLock582(db)
	if err != nil {
		t.Fatal(err)
	}
	defer replacement.Close()
	if err := replacement.VerifyLiveLockPath601(); err != nil {
		t.Fatal(err)
	}
	if err := lock.VerifyLiveLockPath601(); err == nil {
		t.Fatal("old holder accepted replaced lock")
	}
}

func TestLiveLockContinuityRejectsPermissionDrift603(t *testing.T) {
	lock, err := acquireLiveSenderLock582(filepath.Join(t.TempDir(), "faucet.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := os.Chmod(lock.path, 0644); err != nil {
		t.Fatal(err)
	}
	if err := lock.VerifyLiveLockPath601(); err == nil {
		t.Fatal("permission drift accepted")
	}
}
