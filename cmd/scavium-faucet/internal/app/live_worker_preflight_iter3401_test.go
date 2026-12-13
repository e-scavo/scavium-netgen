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

type cancellingFirstRPC3401 struct {
	workerChain2782
	cancel context.CancelFunc
	calls  int
}

func (r *cancellingFirstRPC3401) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	r.cancel()
	return big.NewInt(31337), nil
}
func TestWorker3401CancelledDuringFirstRPCNeverCallsReconciler(t *testing.T) {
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
	rpc := &cancellingFirstRPC3401{cancel: cancel}
	calls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { calls++; return nil })
	if err := gate(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled RPC allowed reconciliation: %v", err)
	}
	if calls != 0 || rpc.calls != 1 {
		t.Fatalf("reconciler=%d rpc=%d", calls, rpc.calls)
	}
}
