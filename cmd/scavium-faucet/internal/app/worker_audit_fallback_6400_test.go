package app

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

type auditPrimary6400 struct{ chain.ChainClient }

func (auditPrimary6400) ChainID(context.Context) (*big.Int, error)   { return big.NewInt(31337), nil }
func (auditPrimary6400) BlockNumber(context.Context) (uint64, error) { return 100, nil }
func (auditPrimary6400) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	return &types.Header{Number: n}, nil
}

func TestWorkerAuditFallback6400Wiring(t *testing.T) {
	cfg, err := config.FromEnv(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	base := auditPrimary6400{}
	got, err := workerAuditReadClient6400(context.Background(), cfg, "primary", base)
	if err != nil || got != base {
		t.Fatalf("disabled must preserve primary: %v", err)
	}
	cfg.WorkerAuditReadFailoverEnabled = true
	cfg.ChainID = 31337
	cfg.RPCURL = "primary"
	cfg.RPCSecondaryURLs = []string{"secondary"}
	got, err = workerAuditReadClient6400(context.Background(), cfg, "primary", base)
	if err != nil || got == base {
		t.Fatalf("opt-in must give read-only adapter: %v", err)
	}
	if err = got.SendTransaction(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "never broadcasts") {
		t.Fatalf("fallback permits sends: %v", err)
	}
	if _, err = workerAuditReadClient6400(context.Background(), cfg, "primary", nil); err == nil {
		t.Fatal("nil primary accepted")
	}
	cfg.RPCSecondaryURLs = nil
	if _, err = workerAuditReadClient6400(context.Background(), cfg, "primary", base); err == nil {
		t.Fatal("no standby accepted")
	}
}
