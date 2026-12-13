package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter550: an interface containing a nil canonical client must fail before
// type assertion, RPC invocation or lease acquisition.
func TestLive550TypedNilCanonicalClientFailsClosed(t *testing.T) {
	var typedNil *emptyCanonicalRPC474
	var client chain.ChainClient = typedNil
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	cb, err := liveRecoveryCallback472(cfg, &sqlite.Store{}, client)
	if cb != nil || err == nil || !strings.Contains(err.Error(), "requires store and chain client") {
		t.Fatalf("typed nil callback=%v err=%v", cb != nil, err)
	}
}

// Iter551: both enabled and disabled startup must reject a typed-nil RPC
// rather than panicking or reporting a clean reconciliation.
func TestLive551StartupRejectsTypedNilClientBothModes(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "startup-typednil.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var client chain.ChainClient = (*emptyCanonicalRPC474)(nil)
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	for _, enabled := range []bool{false, true} {
		cfg.WorkerEnabled = enabled
		err := liveStartupRecovery475(context.Background(), cfg, store, client)
		if err == nil || !strings.Contains(err.Error(), "requires store and chain client") {
			t.Fatalf("enabled=%v err=%v", enabled, err)
		}
	}
}

// Iter552: a real, non-nil canonical wrapper remains accepted, preserving
// the existing no-RPC empty-journal startup path.
func TestLive552EmptyJournalStartupStillWorks(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "startup-valid.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	cfg.WorkerEnabled = true
	if err := liveStartupRecovery475(context.Background(), cfg, store, emptyCanonicalRPC474{}); err != nil {
		t.Fatalf("valid empty journal: %v", err)
	}
}
