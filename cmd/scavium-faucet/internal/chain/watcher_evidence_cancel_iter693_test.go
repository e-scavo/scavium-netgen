package chain

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type cancelAfterInventory693 struct {
	*fakeWatcherStore
	cancel       context.CancelFunc
	pendingCalls int
	stuckCalls   int
}

func (s *cancelAfterInventory693) ListPendingTransactions(ctx context.Context, limit int) ([]domain.PendingTx, error) {
	s.pendingCalls++
	rows, err := s.fakeWatcherStore.ListPendingTransactions(ctx, limit)
	s.cancel()
	return rows, err
}
func (s *cancelAfterInventory693) ListStuckSending(ctx context.Context, timeout time.Duration, limit int) ([]domain.Claim, error) {
	s.stuckCalls++
	rows, err := s.fakeWatcherStore.ListStuckSending(ctx, timeout, limit)
	s.cancel()
	return rows, err
}
func TestWatcher693CancellationAfterPendingInventory(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	hash := common.HexToHash("0x6931")
	store := &cancelAfterInventory693{fakeWatcherStore: &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c693", TxHash: hash}}}, cancel: cancel}
	err := NewWatcher(store, &fakeChainForWatcher{blockNum: 100}, WatcherConfig{BatchSize: 1}, nil).watchReceipts(ctx)
	if !errors.Is(err, context.Canceled) || store.pendingCalls != 1 {
		t.Fatalf("expected cancellation after inventory, got %v", err)
	}
}
func TestWatcher693CancellationAfterStuckInventory(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := &cancelAfterInventory693{fakeWatcherStore: &fakeWatcherStore{stuck: []domain.Claim{{ID: "c693"}}}, cancel: cancel}
	err := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 1}, nil).reconcileStuck(ctx)
	if !errors.Is(err, context.Canceled) || store.stuckCalls != 1 {
		t.Fatalf("expected cancellation after stuck inventory, got %v", err)
	}
}
func TestWatcher693InvalidLogsRejectedBeforeConfirmationDepth(t *testing.T) {
	hash := common.HexToHash("0x6932")
	cases := []struct {
		name string
		logs []*types.Log
	}{
		{"nil-event", []*types.Log{nil}},
		{"removed-event", []*types.Log{{Removed: true}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			receipt := successReceipt(90, 21000)
			receipt.Logs = tc.logs
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c693", TxHash: hash}}}
			rpc := &fakeChainForWatcher{blockNum: 90, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
			err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
			if err == nil {
				t.Fatal("malformed receipt event passed before confirmation depth")
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("malformed event caused terminal transition")
			}
		})
	}
}
func TestWatcher693ValidLogsBeforeConfirmationDepthRemainPending(t *testing.T) {
	hash := common.HexToHash("0x6933")
	receipt := successReceipt(90, 21000)
	receipt.Logs = []*types.Log{{}}
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c693", TxHash: hash}}}
	rpc := &fakeChainForWatcher{blockNum: 90, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
	if err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("unconfirmed transaction finalized")
	}
}
