package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/worker"

	"github.com/ethereum/go-ethereum/common"
)

// A committed ACK with a lost response must survive process restart without
// rebroadcasting the first claim. The next queued claim may be processed only
// after the new worker has observed the durable terminal state.
func TestWorker3850LostAckRestartContinuesWithoutDuplicate(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ack-restart.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first3850", "second3850"} {
		if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, "0x0000000000000000000000000000000000000001"); err != nil {
			t.Fatal(err)
		}
	}
	sender := &sender3844{}
	cfg := worker.DefaultConfig()
	cfg.BatchSize = 2
	cfg.PollInterval = time.Millisecond
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	err = worker.New(&ackCommitBoundary3844{Store: s, lostResponse: true}, sender, cfg, nil).Run(runCtx)
	cancel()
	if err == nil || !strings.Contains(err.Error(), "lost response") || sender.calls.Load() != 1 {
		t.Fatalf("initial ACK boundary: %v sends=%d", err, sender.calls.Load())
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	firstHash := common.BigToHash(big.NewInt(384401))
	if ok, e := restarted.InspectDurableAck2749(ctx, "first3850", firstHash); e != nil || !ok {
		t.Fatalf("first ACK not durable after restart: %v %v", ok, e)
	}
	// On a loaded machine the worker may not even be scheduled within 75ms.
	// Observe the second durable ACK rather than assuming a fixed amount of
	// CPU time. Cancel as soon as the evidence appears; no third send is allowed.
	restartCtx, restartCancel := context.WithTimeout(ctx, 12*time.Second)
	done := make(chan error, 1)
	go func() { done <- worker.New(restarted, sender, cfg, nil).Run(restartCtx) }()
	secondHash := common.BigToHash(big.NewInt(384402))
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	var secondDurable bool
	for !secondDurable && restartCtx.Err() == nil && sender.calls.Load() <= 2 {
		ok, e := restarted.InspectDurableAck2749(ctx, "second3850", secondHash)
		if e == nil && ok {
			secondDurable = true
			break
		}
		select {
		case <-ticker.C:
		case <-restartCtx.Done():
		}
	}
	restartCancel()
	<-done
	if !secondDurable || sender.calls.Load() != 2 {
		t.Fatalf("restart must durably ACK only second claim: durable=%v sends=%d", secondDurable, sender.calls.Load())
	}
}
