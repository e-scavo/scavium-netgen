package sqlite

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"
)

// Only the submission boundary is synthetic. It persists genuinely signed
// ERC20 bytes into the real journal before returning economic payout metadata,
// exactly the combination that triggered the pre-6568 worker ACK failure.
// It has no network connection and never calls an RPC send method.
type workerERC20Sender6568 struct {
	store  *Store
	signed *types.Transaction
	calls  int
}

func (s *workerERC20Sender6568) Send(ctx context.Context, c domain.Claim) (domain.Transaction, error) {
	s.calls++
	if s.calls != 1 {
		return domain.Transaction{}, fmt.Errorf("unexpected repeated synthetic payout")
	}
	from, err := types.Sender(types.LatestSignerForChainID(s.signed.ChainId()), s.signed)
	if err != nil {
		return domain.Transaction{}, err
	}
	raw, err := s.signed.MarshalBinary()
	if err != nil {
		return domain.Transaction{}, err
	}
	if err = s.store.PrepareSignedTransaction(ctx, c.ID, s.signed.Hash(), raw, s.signed.Nonce(), from, s.signed.ChainId().Int64()); err != nil {
		return domain.Transaction{}, err
	}
	now := time.Now().UTC()
	return domain.Transaction{Hash: s.signed.Hash(), From: from, To: c.Address, ValueWei: c.AmountWei,
		TokenID: c.TokenID, TokenSymbol: c.TokenSymbol, TokenType: c.TokenType, TokenAddress: c.TokenAddress, TokenDecimals: c.TokenDecimals,
		Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}, nil
}

// All database methods remain real; callbacks stop public polling loops at a
// proven boundary, without sleeps or timing-dependent database polling.
type workerERC20Store6568 struct {
	*Store
	onAck, onEmpty             context.CancelFunc
	ackObserved, emptyObserved bool
}

func (s *workerERC20Store6568) InspectDurableAck2749(ctx context.Context, id string, hash common.Hash) (bool, error) {
	ok, err := s.Store.InspectDurableAck2749(ctx, id, hash)
	if err == nil && ok && s.onAck != nil {
		s.ackObserved = true
		s.onAck()
	}
	return ok, err
}

func (s *workerERC20Store6568) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	claims, err := s.Store.DequeueOneForPayout(ctx)
	if err == nil && len(claims) == 0 && s.onEmpty != nil {
		s.emptyObserved = true
		s.onEmpty()
	}
	return claims, err
}

type watcherERC20Store6568 struct {
	*Store
	onConfirmed, onEmpty             context.CancelFunc
	confirmedObserved, emptyObserved bool
}

func (s *watcherERC20Store6568) ConfirmObservedTransaction642(ctx context.Context, id string, hash common.Hash, block, gas uint64) error {
	err := s.Store.ConfirmObservedTransaction642(ctx, id, hash, block, gas)
	if err == nil && s.onConfirmed != nil {
		s.confirmedObserved = true
		s.onConfirmed()
	}
	return err
}

func (s *watcherERC20Store6568) ListPendingTransactions(ctx context.Context, limit int) ([]domain.PendingTx, error) {
	pending, err := s.Store.ListPendingTransactions(ctx, limit)
	if err == nil && len(pending) == 0 && s.onEmpty != nil {
		s.emptyObserved = true
		s.onEmpty()
	}
	return pending, err
}

type watcherERC20RPC6568 struct {
	*reconciliationRPC86
	signed *types.Transaction
}

func (r *watcherERC20RPC6568) TransactionByHash(context.Context, common.Hash) (*types.Transaction, bool, error) {
	return r.signed, false, nil
}

func TestIter6568WorkerACKRestartWatcherFundedERC20Once(t *testing.T) {
	f := fundedClaimFixturePrepared6568(t, false, false)
	ctx := context.Background()
	sender := &workerERC20Sender6568{store: f.s, signed: f.signed}
	cfg := worker.DefaultConfig()
	cfg.PollInterval, cfg.BatchSize = time.Millisecond, 1
	runCtx, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	queue := &workerERC20Store6568{Store: f.s, onAck: stop}
	if err := worker.New(queue, sender, cfg, nil).Run(runCtx); err != nil || !queue.ackObserved || sender.calls != 1 {
		t.Fatalf("worker failed before durable ERC20 ACK: ack=%v sends=%d err=%v", queue.ackObserved, sender.calls, err)
	}
	claim, err := f.s.GetClaim(ctx, f.claim.ID)
	if err != nil || claim.Status != domain.ClaimStatusSent {
		t.Fatalf("worker claim=%+v err=%v", claim, err)
	}
	// Close and reopen the physical database after the ACK. A fresh worker
	// must see no queued work and must not invoke even the synthetic sender.
	if err = f.s.Close(); err != nil {
		t.Fatal(err)
	}
	f.s, err = Open(f.path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.s.Close()
	sender.store = f.s
	restartCtx, restartStop := context.WithTimeout(ctx, 5*time.Second)
	defer restartStop()
	restarted := &workerERC20Store6568{Store: f.s, onEmpty: restartStop}
	if err = worker.New(restarted, sender, cfg, nil).Run(restartCtx); err != nil || !restarted.emptyObserved || sender.calls != 1 {
		t.Fatalf("restarted worker changed payout: empty=%v sends=%d err=%v", restarted.emptyObserved, sender.calls, err)
	}
	wcfg := chain.DefaultWatcherConfig()
	wcfg.PollInterval, wcfg.MinConfirmations, wcfg.StuckTimeout = time.Millisecond, 3, time.Hour
	watchCtx, watchStop := context.WithTimeout(ctx, 5*time.Second)
	defer watchStop()
	store := &watcherERC20Store6568{Store: f.s, onConfirmed: watchStop}
	rpc := &watcherERC20RPC6568{reconciliationRPC86: f.rpc, signed: f.signed}
	if err = chain.NewWatcher(store, rpc, wcfg, nil).RequireReceiptFence642().Run(watchCtx); err != nil || !store.confirmedObserved {
		t.Fatalf("watcher failed funded canonical finalization: confirmed=%v err=%v", store.confirmedObserved, err)
	}
	assertFundedSettlement6568(t, f, true)
	// A new watcher sees no pending payment; balances and counters remain
	// unchanged without another submission or another financial debit.
	againCtx, againStop := context.WithTimeout(ctx, 5*time.Second)
	defer againStop()
	again := &watcherERC20Store6568{Store: f.s, onEmpty: againStop}
	if err = chain.NewWatcher(again, rpc, wcfg, nil).RequireReceiptFence642().Run(againCtx); err != nil || !again.emptyObserved {
		t.Fatalf("repeated watcher did not remain empty: %v", err)
	}
	assertFundedSettlement6568(t, f, true)
	if sender.calls != 1 || f.rpc.sends != 0 {
		t.Fatalf("payout repeated: synthetic=%d rpc=%d", sender.calls, f.rpc.sends)
	}
}
