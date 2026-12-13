package app

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/core/types"
)

// The canonical receipt preflight must not issue header RPC for an empty
// journal. Startup additionally verifies ChainID before enabling the worker.
type emptyCanonicalRPC474 struct{ chain.ChainClient }

func (emptyCanonicalRPC474) ChainID(context.Context) (*big.Int, error) { return big.NewInt(31337), nil }

func (emptyCanonicalRPC474) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	panic("unexpected canonical RPC")
}

func TestLiveRecoveryBindingRejectsUnsafeClients474(t *testing.T) {
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	for _, tc := range []struct {
		name   string
		client chain.ChainClient
		want   string
	}{
		{"missing-client", nil, "requires store and chain client"},
		{"noncanonical", struct{ chain.ChainClient }{}, "canonical header RPC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cb, err := liveRecoveryCallback472(cfg, &sqlite.Store{}, tc.client)
			if cb != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("callback=%v error=%v", cb != nil, err)
			}
		})
	}
	cfg.MinConfirmations = 0
	if cb, err := liveRecoveryCallback472(cfg, &sqlite.Store{}, emptyCanonicalRPC474{}); cb != nil || err == nil {
		t.Fatalf("zero confirmations: callback=%v error=%v", cb != nil, err)
	}
}

func TestLiveRecoveryBindingEmptyJournalAndRepeatedPoll474(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "recovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	for i := 0; i < 3; i++ {
		cb, err := liveRecoveryCallback472(cfg, s, emptyCanonicalRPC474{})
		if err != nil {
			t.Fatal(err)
		}
		if err := cb(context.Background()); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
}
