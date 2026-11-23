package chain

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2079: a revoked process lease must block inventory reads themselves,
// not merely prevent a terminal transition after a read has already happened.
type preflightReadSpy2079 struct {
	*fakeWatcherStore
	pendingReads int
	stuckReads   int
}

func (s *preflightReadSpy2079) ListPendingTransactions(ctx context.Context, limit int) ([]domain.PendingTx, error) {
	s.pendingReads++
	return s.fakeWatcherStore.ListPendingTransactions(ctx, limit)
}
func (s *preflightReadSpy2079) ListStuckSending(ctx context.Context, d time.Duration, limit int) ([]domain.Claim, error) {
	s.stuckReads++
	return s.fakeWatcherStore.ListStuckSending(ctx, d, limit)
}
func TestWatcher2079RevokedLeaseBlocksInventoryReads(t *testing.T) {
	for _, route := range []string{"pending", "stuck"} {
		t.Run(route, func(t *testing.T) {
			store := &preflightReadSpy2079{fakeWatcherStore: &fakeWatcherStore{}}
			w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 1, StuckTimeout: time.Second}, nil)
			sentinel := errors.New("lease revoked")
			w.WithSafetyGuard612(func(context.Context) error { return sentinel })
			var err error
			if route == "pending" {
				err = w.watchReceipts(context.Background())
			} else {
				err = w.reconcileStuck(context.Background())
			}
			if !errors.Is(err, sentinel) {
				t.Fatalf("expected ownership failure, got %v", err)
			}
			if store.pendingReads != 0 || store.stuckReads != 0 {
				t.Fatalf("read after lease loss: pending=%d stuck=%d", store.pendingReads, store.stuckReads)
			}
		})
	}
}
func TestWatcher2079CanceledContextBlocksInventoryReads(t *testing.T) {
	for _, route := range []string{"pending", "stuck"} {
		t.Run(route, func(t *testing.T) {
			store := &preflightReadSpy2079{fakeWatcherStore: &fakeWatcherStore{}}
			w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 1}, nil)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			var err error
			if route == "pending" {
				err = w.watchReceipts(ctx)
			} else {
				err = w.reconcileStuck(ctx)
			}
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation, got %v", err)
			}
			if store.pendingReads != 0 || store.stuckReads != 0 {
				t.Fatalf("read after cancellation: pending=%d stuck=%d", store.pendingReads, store.stuckReads)
			}
		})
	}
}
