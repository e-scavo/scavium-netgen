package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type watcherFailStore618 struct {
	*fakeWatcherStore
	pendingErr, stuckErr, confirmErr, failErr error
}

func (s *watcherFailStore618) ListPendingTransactions(ctx context.Context, limit int) ([]domain.PendingTx, error) {
	if s.pendingErr != nil {
		return nil, s.pendingErr
	}
	return s.fakeWatcherStore.ListPendingTransactions(ctx, limit)
}
func (s *watcherFailStore618) ListStuckSending(ctx context.Context, d time.Duration, limit int) ([]domain.Claim, error) {
	if s.stuckErr != nil {
		return nil, s.stuckErr
	}
	return s.fakeWatcherStore.ListStuckSending(ctx, d, limit)
}
func (s *watcherFailStore618) ConfirmTransaction(ctx context.Context, id string, b, g uint64) error {
	if s.confirmErr != nil {
		return s.confirmErr
	}
	return s.fakeWatcherStore.ConfirmTransaction(ctx, id, b, g)
}
func (s *watcherFailStore618) FailTransaction(ctx context.Context, id, reason string) error {
	if s.failErr != nil {
		return s.failErr
	}
	return s.fakeWatcherStore.FailTransaction(ctx, id, reason)
}
func TestWatcher618StoreReadFailuresStopRun(t *testing.T) {
	for _, tc := range []struct {
		name           string
		pending, stuck bool
	}{{"pending", true, false}, {"stuck", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			s := &watcherFailStore618{fakeWatcherStore: &fakeWatcherStore{}}
			sentinel := errors.New("sqlite unavailable")
			if tc.pending {
				s.pendingErr = sentinel
			} else {
				s.stuckErr = sentinel
			}
			w := NewWatcher(s, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1}, nil)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			err := w.Run(ctx)
			if !errors.Is(err, sentinel) {
				t.Fatalf("expected store error, got %v", err)
			}
		})
	}
}
func TestWatcher618TerminalWriteFailuresStopBatch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status uint64
	}{{"confirmed", types.ReceiptStatusSuccessful}, {"reverted", types.ReceiptStatusFailed}} {
		t.Run(tc.name, func(t *testing.T) {
			hash := common.HexToHash("0x1234")
			sentinel := errors.New("sqlite commit uncertain")
			s := &watcherFailStore618{fakeWatcherStore: &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-1", TxHash: hash}, {ClaimID: "claim-2", TxHash: common.HexToHash("0x5678")}}}}
			if tc.status == types.ReceiptStatusSuccessful {
				s.confirmErr = sentinel
			} else {
				s.failErr = sentinel
			}
			chain := &fakeChainForWatcher{blockNum: 20, receipts: map[common.Hash]*types.Receipt{hash: {Status: tc.status, BlockNumber: big.NewInt(10), GasUsed: 21000}}}
			w := NewWatcher(s, chain, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 2, MinConfirmations: 1}, nil)
			err := w.watchReceipts(context.Background())
			if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), "claim-1") {
				t.Fatalf("expected claim-specific fail stop, got %v", err)
			}
			if len(s.confirmed) != 0 || len(s.failed) != 0 {
				t.Fatal("unexpected terminal writes after store error")
			}
		})
	}
}
