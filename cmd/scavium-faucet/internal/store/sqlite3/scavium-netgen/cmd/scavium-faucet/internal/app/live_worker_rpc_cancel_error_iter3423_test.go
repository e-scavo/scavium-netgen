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

type cancelledErrorRPC3423 struct {
	workerChain2782
	cancel   context.CancelFunc
	calls    int
	cancelOn int
}

func (r *cancelledErrorRPC3423) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	if r.calls == r.cancelOn {
		r.cancel()
		return nil, errors.New("transport interrupted during shutdown")
	}
	return big.NewInt(31337), nil
}
func TestWorker3423CancelledFirstRPCError(t *testing.T) {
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
	rpc := &cancelledErrorRPC3423{cancel: cancel, cancelOn: 1}
	called := 0
	err = liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { called++; return nil })(ctx)
	if !errors.Is(err, context.Canceled) || called != 0 || rpc.calls != 1 {
		t.Fatalf("err=%v callback=%d rpc=%d", err, called, rpc.calls)
	}
}
func TestWorker3424CancelledFinalRPCError(t *testing.T) {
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
	rpc := &cancelledErrorRPC3423{cancel: cancel, cancelOn: 2}
	called := 0
	err = liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { called++; return nil })(ctx)
	if !errors.Is(err, context.Canceled) || called != 1 || rpc.calls != 2 {
		t.Fatalf("err=%v callback=%d rpc=%d", err, called, rpc.calls)
	}
}
