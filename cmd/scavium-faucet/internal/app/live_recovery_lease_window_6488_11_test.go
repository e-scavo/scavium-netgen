package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// The production recovery lease must tolerate SQLite's configured 5-second
// busy timeout even when renewal starts after one third of the lease. A lease
// can still fail closed: this is not an allowance for expired-token writes.
func TestLiveRecoveryLeaseWindow6488_11(t *testing.T) {
	const sqliteBusyTimeout = 5 * time.Second
	if liveRecoveryLeaseTTL6488_11/2 <= sqliteBusyTimeout {
		t.Fatalf("renewal budget %s does not exceed SQLite busy timeout %s", liveRecoveryLeaseTTL6488_11/2, sqliteBusyTimeout)
	}
	if liveRecoveryLeaseTTL6488_11 < 4*sqliteBusyTimeout || liveRecoveryLeaseTTL6488_11 > time.Minute {
		t.Fatalf("production recovery lease outside operational bounds: %s", liveRecoveryLeaseTTL6488_11)
	}
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "recovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	cb, err := liveRecoveryCallback472(cfg, s, emptyCanonicalRPC474{})
	if err != nil {
		t.Fatal(err)
	}
	if err := cb(context.Background()); err != nil {
		t.Fatalf("production recovery with empty journal: %v", err)
	}
	// A second pass must acquire a new generation (first lease released).
	if err := cb(context.Background()); err != nil {
		t.Fatalf("production recovery after release: %v", err)
	}
}
