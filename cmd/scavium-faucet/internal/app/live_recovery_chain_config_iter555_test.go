package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// Iter554: an empty database must not make an invalid production chain
// configuration appear safe merely because no RPC lookup is necessary.
func TestLiveRecovery554RejectsInvalidChainConfiguration(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "recovery.db"))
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
// startup path; only the network identity RPC is required.
func TestLiveRecovery555ValidChainStillStartsEmptyJournal(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "recovery.db"))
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
