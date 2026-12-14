package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Iter2724: the RPC lock must never follow a pre-existing symlink. A
// redirected lock path could make two SQLite processes use different inodes
// and defeat the process-level exclusion even with a durable journal marker.
func TestBroadcast2724RejectSymlinkLockPath(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux flock and O_NOFOLLOW")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "claims.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	target := filepath.Join(dir, "redirected.lock")
	if err := os.WriteFile(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path+".broadcast-rpc.lock"); err != nil {
		t.Fatal(err)
	}
	if f, err := s.broadcastLockFile(context.Background()); err == nil {
		unlockBroadcastFile(f)
		t.Fatal("symlink lock path accepted")
	}
	if err := os.Remove(path + ".broadcast-rpc.lock"); err != nil {
		t.Fatal(err)
	}
	f, err := s.broadcastLockFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	unlockBroadcastFile(f)
}

// Iter2725: reject multiple directory entries for the same lock inode.
// This prevents an alias from being used to bypass the canonical lock path.
func TestBroadcast2725RejectHardlinkedLockPath(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux flock")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "claims.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	lockPath := path + ".broadcast-rpc.lock"
	if err := os.WriteFile(lockPath, nil, 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias.lock")
	if err := os.Link(lockPath, alias); err != nil {
		t.Fatal(err)
	}
	if f, err := s.broadcastLockFile(context.Background()); err == nil {
		unlockBroadcastFile(f)
		t.Fatal("multiply-linked lock accepted")
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	f, err := s.broadcastLockFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	unlockBroadcastFile(f)
}
