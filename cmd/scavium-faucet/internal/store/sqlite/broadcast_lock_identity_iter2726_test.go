package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Iter2726: replacing a pathname must not make an orphaned descriptor
// appear to own the canonical cross-process RPC lock.
func TestBroadcast2726RejectReplacedLockIdentity(t *testing.T) {
	dir := t.TempDir()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(dir, "claims.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	f, err := s.broadcastLockFile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer unlockBroadcastFile(f)
	old := f.Name() + ".old"
	if err := os.Rename(f.Name(), old); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.Name(), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateBroadcastLockIdentity2726(f); err == nil || !strings.Contains(err.Error(), "identity") {
		t.Fatalf("replacement not rejected: %v", err)
	}
	if err := os.Remove(f.Name()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, f.Name()); err != nil {
		t.Fatal(err)
	}
	if err := validateBroadcastLockIdentity2726(f); err != nil {
		t.Fatal(err)
	}
}
