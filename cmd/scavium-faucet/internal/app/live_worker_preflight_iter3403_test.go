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

type cancellingSecondRPC3403 struct {
	workerChain2782
	cancel context.CancelFunc
	calls  int
}

func (r *cancellingSecondRPC3403) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.calls == 2 {
		r.cancel()
	}
	return big.NewInt(31337), nil
}
func TestWorker3403CancellationDuringSecondRPCStopsBeforeInventory(t *testing.T) {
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
	rpc := &cancellingSecondRPC3403{cancel: cancel}
	ran := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { ran++; return nil })
	if err := gate(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled cycle accepted: %v", err)
	}
	if ran != 1 || rpc.calls != 2 {
		t.Fatalf("callback=%d rpc=%d", ran, rpc.calls)
	}
}
