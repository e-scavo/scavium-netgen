package app

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

type recoveredRPC3411 struct {
	workerChain2782
	calls int
}

func (r *recoveredRPC3411) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.calls == 3 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}

// After a rejected cycle, a subsequently restored RPC must pass a new complete
// identity check. The failed cycle must not have invoked the reconciler.
func TestWorker3411RestoredRPCRequiresFreshPreflight(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &recoveredRPC3411{}
	callbacks := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { callbacks++; return nil })
	if err := gate(context.Background()); err != nil {
		t.Fatalf("first cycle: %v", err)
	}
	if err := gate(context.Background()); err == nil {
		t.Fatal("wrong network accepted")
	}
	if callbacks != 1 {
		t.Fatalf("reconciler ran on wrong network: %d", callbacks)
	}
	if err := gate(context.Background()); err != nil {
		t.Fatalf("restored cycle: %v", err)
	}
	if callbacks != 2 || rpc.calls != 5 {
		t.Fatalf("callbacks=%d rpc=%d", callbacks, rpc.calls)
	}
}
