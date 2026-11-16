package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
	"scavium-netgen/cmd/scavium-faucet/internal/version"
)

// Cancels after the underlying inventory returns, reproducing an in-flight
// cancellation rather than a context cancelled before Run starts.
type cancelInventoryRun694 struct {
	*fakeWatcherStore
	cancel  context.CancelFunc
	onStuck bool
}

func (s *cancelInventoryRun694) ListPendingTransactions(ctx context.Context, limit int) ([]domain.PendingTx, error) {
	rows, err := s.fakeWatcherStore.ListPendingTransactions(ctx, limit)
	if !s.onStuck {
		s.cancel()
	}
	return rows, err
}
func (s *cancelInventoryRun694) ListStuckSending(ctx context.Context, timeout time.Duration, limit int) ([]domain.Claim, error) {
	rows, err := s.fakeWatcherStore.ListStuckSending(ctx, timeout, limit)
	if s.onStuck {
		s.cancel()
	}
	return rows, err
}
func TestWatcher694RunCleanCancellationDuringInventory(t *testing.T) {
	for _, onStuck := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		store := &cancelInventoryRun694{fakeWatcherStore: &fakeWatcherStore{}, cancel: cancel, onStuck: onStuck}
		w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1}, nil)
		if err := w.Run(ctx); err != nil {
			t.Fatalf("onStuck=%v: clean shutdown returned %v", onStuck, err)
		}
		cancel()
	}
}
func TestWatcher695RevertedMetricOnlyAfterPersistence(t *testing.T) {
	hash := common.HexToHash("0x6951")
	sentinel := errors.New("sqlite commit rejected")
	store := &watcherFailStore618{fakeWatcherStore: &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c695", TxHash: hash}}}, failErr: sentinel}
	rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: {Status: types.ReceiptStatusFailed, BlockNumber: big.NewInt(90), GasUsed: 21000}}}
	metrics := observability.NewRuntimeMetrics(version.Info{})
	w := NewWatcherWithMetrics(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil, metrics)
	if err := w.watchReceipts(context.Background()); !errors.Is(err, sentinel) {
		t.Fatalf("expected persistence failure, got %v", err)
	}
	if got := metrics.Snapshot(time.Now()).Watcher.Reverted; got != 0 {
		t.Fatalf("failed persistence incremented reverted metric: %d", got)
	}
	store.failErr = nil
	if err := w.watchReceipts(context.Background()); err != nil {
		t.Fatalf("retry after repairing store: %v", err)
	}
	if got := metrics.Snapshot(time.Now()).Watcher.Reverted; got != 1 {
		t.Fatalf("successful persistence reverted metric = %d, want 1", got)
	}
}
