package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// Iter475-477: disabled startup must be observational, while enabled startup
// must require the canonical fenced callback and reject invalid configuration.
func TestLiveStartupRecovery477EnabledAndDisabled(t *testing.T) {
	store, err := testfixture.Open(t, filepath.Join(t.TempDir(), "startup.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := config.Defaults()
	cfg.MinConfirmations = 3
	rpc := emptyCanonicalRPC474{}
	cfg.WorkerEnabled = false
	if err := liveStartupRecovery475(context.Background(), cfg, store, rpc); err != nil {
		t.Fatalf("disabled empty startup: %v", err)
	}
	cfg.WorkerEnabled = true
	if err := liveStartupRecovery475(context.Background(), cfg, store, rpc); err != nil {
		t.Fatalf("enabled fenced startup: %v", err)
	}
	cfg.MinConfirmations = 0
	if err := liveStartupRecovery475(context.Background(), cfg, store, rpc); err == nil || !strings.Contains(err.Error(), "positive chain ID and confirmations") {
		t.Fatalf("enabled startup bypassed canonical config: %v", err)
	}
	cfg.WorkerEnabled = false
	if err := liveStartupRecovery475(context.Background(), cfg, store, rpc); err == nil || !strings.Contains(err.Error(), "positive chain ID and confirmations") {
		t.Fatalf("disabled startup bypassed canonical config: %v", err)
	}
}

func TestLiveStartupRecovery477InvalidInputs(t *testing.T) {
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	rpc := emptyCanonicalRPC474{}
	if err := liveStartupRecovery475(nil, cfg, nil, rpc); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := liveStartupRecovery475(ctx, cfg, nil, rpc); err != context.Canceled {
		t.Fatalf("cancellation: %v", err)
	}
	if err := liveStartupRecovery475(context.Background(), cfg, nil, rpc); err == nil {
		t.Fatal("nil store accepted")
	}
}
