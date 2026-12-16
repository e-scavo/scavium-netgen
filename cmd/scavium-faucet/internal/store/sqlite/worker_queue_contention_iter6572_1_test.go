package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"
)

type fundedBusyQueue6572_1 struct {
	*workerERC20Store6568
	busy chan error
}

func (q *fundedBusyQueue6572_1) RecoverReceivedClaims(ctx context.Context, n int) (int, error) {
	count, err := q.Store.RecoverReceivedClaims(ctx, n)
	if err != nil {
		select {
		case q.busy <- err:
		default:
		}
	}
	return count, err
}
func (q *fundedBusyQueue6572_1) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	c, err := q.workerERC20Store6568.DequeueOneForPayout(ctx)
	if err != nil {
		select {
		case q.busy <- err:
		default:
		}
	}
	return c, err
}

// Real contention through the worker, a funded ERC20 claim with reserved
// token and gas, and an actual signed journal/ACK/watcher settlement. Only
// the chain submission and receipt RPC are fixtures, not the SQLite writes.
func TestWorker6572_1FundedERC20ContentionExactlyOnce(t *testing.T) {
	for _, status := range []string{"received", "queued"} {
		t.Run(status, func(t *testing.T) {
			f := fundedClaimFixturePrepared6568(t, false, false)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if status == "received" {
				if _, err := f.s.db.ExecContext(ctx, "UPDATE requests SET status='received' WHERE id=?", f.claim.ID); err != nil {
					t.Fatal(err)
				}
			}
			before, err := f.s.FundingSnapshot(ctx, f.owner, f.campaign)
			if err != nil {
				t.Fatal(err)
			}
			other, err := Open(f.path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			conn, err := other.db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
				t.Fatal(err)
			}
			defer conn.ExecContext(context.Background(), "ROLLBACK")
			runCtx, stop := context.WithCancel(ctx)
			defer stop()
			q := &fundedBusyQueue6572_1{workerERC20Store6568: &workerERC20Store6568{Store: f.s, onAck: stop}, busy: make(chan error, 4)}
			sender := &workerERC20Sender6568{store: f.s, signed: f.signed}
			cfg := worker.DefaultConfig()
			cfg.BatchSize, cfg.PollInterval = 1, 250*time.Millisecond
			done := make(chan error, 1)
			go func() { done <- worker.New(q, sender, cfg, nil).Run(runCtx) }()
			finished := false
			defer func() {
				stop()
				if !finished {
					<-done
				}
			}()
			select {
			case busy := <-q.busy:
				var marked *domain.QueueContention6572_1
				if !errors.As(busy, &marked) {
					t.Fatalf("missing rollback witness: %v", busy)
				}
				want := domain.QueueReserve6572_1
				if status == "received" {
					want = domain.QueueRecover6572_1
				}
				if marked.Stage() != want {
					t.Fatalf("wrong stage: %v", marked)
				}
				t.Logf("real writer contention: %v", busy)
			case err := <-done:
				finished = true
				t.Fatalf("unexpected worker stop: %v", err)
			case <-ctx.Done():
				t.Fatal("no contention")
			}
			during, err := f.s.FundingSnapshot(ctx, f.owner, f.campaign)
			if err != nil || before.TokenPendingWei != during.TokenPendingWei || before.GasPendingWei != during.GasPendingWei ||
				before.TokenAvailableWei != during.TokenAvailableWei || before.GasAvailableWei != during.GasAvailableWei ||
				during.GasSpentWei != "0" || during.TokenSpentWei != "0" || during.ClaimCountPending != 1 {
				t.Fatalf("reservation changed: before=%+v during=%+v err=%v", before, during, err)
			}
			var n int
			if err = f.s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM signed_transaction_attempts").Scan(&n); err != nil || n != 0 {
				t.Fatalf("signed before release: %d %v", n, err)
			}
			if _, err = conn.ExecContext(ctx, "ROLLBACK"); err != nil {
				t.Fatal(err)
			}
			if err = <-done; err != nil {
				finished = true
				t.Fatal(err)
			}
			finished = true
			if !q.ackObserved || sender.calls != 1 {
				t.Fatalf("ack=%t sends=%d", q.ackObserved, sender.calls)
			}
			wcfg := chain.DefaultWatcherConfig()
			wcfg.PollInterval, wcfg.MinConfirmations, wcfg.StuckTimeout = time.Millisecond, 3, time.Hour
			watchCtx, watchStop := context.WithTimeout(ctx, 5*time.Second)
			defer watchStop()
			wstore := &watcherERC20Store6568{Store: f.s, onConfirmed: watchStop}
			rpc := &watcherERC20RPC6568{reconciliationRPC86: f.rpc, signed: f.signed}
			if err = chain.NewWatcher(wstore, rpc, wcfg, nil).RequireReceiptFence642().Run(watchCtx); err != nil || !wstore.confirmedObserved {
				t.Fatalf("confirmation %v", err)
			}
			assertFundedSettlement6568(t, f, true)
			for _, table := range []string{"requests", "transactions", "signed_transaction_attempts", "owner_campaign_funding_claims_6562"} {
				if err = f.s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil || n != 1 {
					t.Fatalf("%s count=%d err=%v", table, n, err)
				}
			}
		})
	}
}
