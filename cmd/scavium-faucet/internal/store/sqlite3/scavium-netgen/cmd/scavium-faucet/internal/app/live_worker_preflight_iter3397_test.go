package app

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// Iter3397: a changed RPC endpoint must not authorize new reservations merely
// because the signed journal is empty. The callback must not execute.
func TestWorker3397EmptyJournalRejectsWrongRPCNetwork(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	for _, id := range []int64{0, 1, 31338} {
		calls, callback := 0, 0
		gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: id, calls: &calls}, func(context.Context) error { callback++; return nil })
		err := gate(context.Background())
		if err == nil || !strings.Contains(err.Error(), "RPC chain identity") {
			t.Fatalf("chain=%d err=%v", id, err)
		}
		if calls != 1 || callback != 0 {
			t.Fatalf("chain=%d rpc=%d callback=%d", id, calls, callback)
		}
	}
}
