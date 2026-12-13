package app

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

type startupDriftRPC3416 struct {
	correctChainStartup2780
	calls  int
	first  int64
	second int64
}

func (r *startupDriftRPC3416) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.calls == 1 {
		return big.NewInt(r.first), nil
	}
	return big.NewInt(r.second), nil
}

// A clean journal cannot authorize startup against an endpoint on another
// network. The RPC identity is required even if no receipt lookup is needed.
func TestStartup3416EmptyJournalWrongNetworkRejected(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &startupDriftRPC3416{first: 1, second: 1}
	err = liveStartupRecovery475(context.Background(), cfg, s, rpc)
	if err == nil || !strings.Contains(err.Error(), "chain identity changed") {
		t.Fatalf("wrong network accepted: %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("checks=%d want 1", rpc.calls)
	}
}

// A wrong network must not poison later startup: the next attempt checks
// the current RPC identity independently, then permits a clean startup.
func TestStartup3417WrongNetworkThenRecovered(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &startupDriftRPC3416{first: 1, second: 31337}
	if err := liveStartupRecovery475(context.Background(), cfg, s, rpc); err == nil {
		t.Fatal("wrong network accepted")
	}
	if err := liveStartupRecovery475(context.Background(), cfg, s, rpc); err != nil {
		t.Fatalf("restored network rejected: %v", err)
	}
	if rpc.calls != 2 {
		t.Fatalf("checks=%d want 2", rpc.calls)
	}
}
