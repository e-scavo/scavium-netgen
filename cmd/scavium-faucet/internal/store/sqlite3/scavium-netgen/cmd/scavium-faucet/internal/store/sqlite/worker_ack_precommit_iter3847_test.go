package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"
)

// A rejected ACK commit cannot authorize a second payout, including after
// restarting with a fresh SQLite connection. The on-chain send is ambiguous.
func TestWorker3847RejectedAckCommitPreservesSendingAcrossRestart(t *testing.T) {
	for _, failure := range []string{"transaction-insert", "claim-transition"} {
		t.Run(failure, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "rejected-ack.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"first3847", "second3847"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, "0x0000000000000000000000000000000000000001"); err != nil {
					t.Fatal(err)
				}
			}
			triggerSQL := `CREATE TRIGGER reject_ack3847 BEFORE INSERT ON transactions BEGIN SELECT RAISE(ABORT,'simulated rejected ACK commit'); END`
			if failure == "claim-transition" {
				triggerSQL = `CREATE TRIGGER reject_ack3847 BEFORE UPDATE OF status ON requests WHEN NEW.status='sent' BEGIN SELECT RAISE(ABORT,'simulated rejected ACK commit'); END`
			}
			if _, err := s.db.ExecContext(ctx, triggerSQL); err != nil {
				t.Fatal(err)
			}
			sender := &sender3844{}
			cfg := worker.DefaultConfig()
			cfg.BatchSize = 2
			cfg.PollInterval = time.Millisecond
			runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err = worker.New(s, sender, cfg, nil).Run(runCtx)
			cancel()
			if err == nil || !strings.Contains(err.Error(), "simulated rejected ACK commit") || sender.calls.Load() != 1 {
				t.Fatalf("unsafe initial run: %v, sends=%d", err, sender.calls.Load())
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			var status string
			if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='first3847'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("lost sending state: %q %v", status, err)
			}
			hash := common.BigToHash(big.NewInt(384401))
			if ok, err := reopened.InspectDurableAck2749(ctx, "first3847", hash); err != nil || ok {
				t.Fatalf("unexpected durable ACK: %v %v", ok, err)
			}
			if _, err := reopened.db.ExecContext(ctx, `DROP TRIGGER reject_ack3847`); err != nil {
				t.Fatal(err)
			}
			restartCtx, restartCancel := context.WithTimeout(ctx, 40*time.Millisecond)
			_ = worker.New(reopened, sender, cfg, nil).Run(restartCtx)
			restartCancel()
			if sender.calls.Load() != 1 {
				t.Fatalf("restart rebroadcasted while first claim unresolved: %d", sender.calls.Load())
			}
		})
	}
}
