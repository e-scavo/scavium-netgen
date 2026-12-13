package app

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

type startupFinalRPC3418 struct {
	correctChainStartup2780
	cancel        context.CancelFunc
	calls         int
	switchNetwork bool
}

func (r *startupFinalRPC3418) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.cancel != nil {
		r.cancel()
	}
	if r.switchNetwork {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}
func TestStartup3418CancelledFinalRPCWithEmptyJournalFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &startupFinalRPC3418{cancel: cancel}
	err = liveStartupRecovery475(ctx, cfg, s, rpc)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled final RPC accepted: %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("RPC calls=%d want 1", rpc.calls)
	}
}
func TestStartup3419WrongFinalRPCDoesNotAuthorizeLaterStartup(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &startupFinalRPC3418{switchNetwork: true}
	if err := liveStartupRecovery475(context.Background(), cfg, s, rpc); err == nil || !strings.Contains(err.Error(), "chain identity") {
		t.Fatalf("wrong network accepted: %v", err)
	}
	rpc.switchNetwork = false
	if err := liveStartupRecovery475(context.Background(), cfg, s, rpc); err != nil {
		t.Fatalf("restored network rejected: %v", err)
	}
	if rpc.calls != 2 {
		t.Fatalf("RPC calls=%d want 2", rpc.calls)
	}
}
