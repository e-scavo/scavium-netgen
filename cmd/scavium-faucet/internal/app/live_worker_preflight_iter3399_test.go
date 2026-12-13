package app

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

type cancellingRPC3400 struct {
	workerChain2782
	cancel context.CancelFunc
	calls  int
}

func (r *cancellingRPC3400) ChainID(ctx context.Context) (*big.Int, error) {
	r.calls++
	if r.calls == 2 {
		r.cancel()
	}
	return big.NewInt(31337), nil
}

func TestWorker3399CancelledCallbackCannotAuthorizeNextReservation(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	rpcCalls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &rpcCalls}, func(context.Context) error { calls++; cancel(); return nil })
	if err := gate(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled callback authorized next reservation: %v", err)
	}
	if calls != 1 || rpcCalls != 1 {
		t.Fatalf("callback=%d rpc=%d", calls, rpcCalls)
	}
}
func TestWorker3400CancelledDuringRPCRecheckCannotAuthorizeNextReservation(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancellingRPC3400{cancel: cancel}
	calls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { calls++; return nil })
	if err := gate(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled RPC recheck authorized next reservation: %v", err)
	}
	if calls != 1 || rpc.calls != 2 {
		t.Fatalf("callback=%d rpc=%d", calls, rpc.calls)
	}
}
