package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// Iter3395: even an empty journal must never turn an invalid network or
// finality configuration into permission for the next payout reservation.
// This exercises the actual production polling wrapper and durable SQLite.
func TestWorker3395RejectsInvalidConfigurationBeforeCallback(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "recovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tc := range []struct {
		name          string
		chain         int64
		confirmations uint64
	}{
		{"zero-chain", 0, 3}, {"negative-chain", -1, 3}, {"zero-finality", 31337, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.Defaults()
			cfg.ChainID = tc.chain
			cfg.MinConfirmations = tc.confirmations
			rpcCalls := 0
			callbackCalls := 0
			gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &rpcCalls}, func(context.Context) error { callbackCalls++; return nil })
			err := gate(context.Background())
			if err == nil || !strings.Contains(err.Error(), "positive chain ID and confirmations") {
				t.Fatalf("invalid config accepted: %v", err)
			}
			if rpcCalls != 0 || callbackCalls != 0 {
				t.Fatalf("side effects: rpc=%d callback=%d", rpcCalls, callbackCalls)
			}
		})
	}
}

func TestWorker3396ValidConfigurationPreservesEmptyJournalRecovery(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "recovery.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpcCalls := 0
	callbackCalls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &rpcCalls}, func(context.Context) error { callbackCalls++; return nil })
	for i := 0; i < 3; i++ {
		if err := gate(context.Background()); err != nil {
			t.Fatalf("cycle %d: %v", i, err)
		}
	}
	if rpcCalls != 6 || callbackCalls != 3 {
		t.Fatalf("rpc=%d callback=%d", rpcCalls, callbackCalls)
	}
}
