package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter554: an empty database must not make an invalid production chain
// configuration appear safe merely because no RPC lookup is necessary.
func TestLiveRecovery554RejectsInvalidChainConfiguration(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "recovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	for _, id := range []int64{0, -1} {
		cfg.ChainID = id
		callback, err := liveRecoveryCallback472(cfg, store, emptyCanonicalRPC474{})
		if callback != nil || err == nil || !strings.Contains(err.Error(), "positive chain ID") {
			t.Fatalf("chain=%d callback=%v error=%v", id, callback != nil, err)
		}
	}
}

// Iter555: a correctly configured empty journal still passes the fenced
// startup path; no canonical RPC call should be needed in this case.
func TestLiveRecovery555ValidChainStillStartsEmptyJournal(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "recovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.MinConfirmations = 3
	cfg.ChainID = 31337
	if err := liveStartupRecovery475(context.Background(), cfg, store, emptyCanonicalRPC474{}); err != nil {
		t.Fatalf("empty startup recovery: %v", err)
	}
}
