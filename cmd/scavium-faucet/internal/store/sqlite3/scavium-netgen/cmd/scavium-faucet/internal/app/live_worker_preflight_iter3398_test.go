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

type changingChain3398 struct {
	workerChain2782
	calls int
	ids   []int64
}

func (c *changingChain3398) ChainID(context.Context) (*big.Int, error) {
	i := c.calls
	c.calls++
	if i >= len(c.ids) {
		i = len(c.ids) - 1
	}
	return big.NewInt(c.ids[i]), nil
}
func TestWorker3398RPCChangesDuringReconciliation(t *testing.T) {
	for _, ids := range [][]int64{{31337, 1}, {31337, 31337}} {
		s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		cfg := config.Defaults()
		cfg.ChainID = 31337
		cfg.MinConfirmations = 3
		rpc := &changingChain3398{ids: ids}
		callback := 0
		gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, func(context.Context) error { callback++; return nil })
		err = gate(context.Background())
		if ids[1] != 31337 {
			if err == nil || !strings.Contains(err.Error(), "changed during reconciliation") {
				t.Fatalf("ids=%v err=%v", ids, err)
			}
		} else if err != nil {
			t.Fatalf("stable network: %v", err)
		}
		if callback != 1 || rpc.calls != 2 {
			t.Fatalf("callback=%d rpc=%d", callback, rpc.calls)
		}
		s.Close()
	}
}
