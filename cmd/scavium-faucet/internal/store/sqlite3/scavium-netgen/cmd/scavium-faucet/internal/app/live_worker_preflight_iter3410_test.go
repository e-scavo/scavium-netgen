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

// A stable first polling cycle does not authorize later cycles to reuse its
// RPC identity. This models an endpoint being switched between worker polls.
type switchingBetweenPolls3410 struct {
	workerChain2782
	calls int
}

func (r *switchingBetweenPolls3410) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.calls > 2 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}
func TestWorker3410RPCSwitchBetweenPollingCyclesFailsClosed(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &switchingBetweenPolls3410{}
	callbacks := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { callbacks++; return nil })
	if err := gate(context.Background()); err != nil {
		t.Fatalf("first cycle: %v", err)
	}
	if err := gate(context.Background()); err == nil || !strings.Contains(err.Error(), "chain identity") {
		t.Fatalf("second cycle accepted changed RPC: %v", err)
	}
	if callbacks != 1 || rpc.calls != 3 {
		t.Fatalf("callbacks=%d RPC=%d; expected no callback after network change", callbacks, rpc.calls)
	}
}
