package chain

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWatcher2134StuckInventoryChecksOwnershipPerRow(t *testing.T) {
	w := NewWatcher(&fakeWatcherStore{stuck: []domain.Claim{{ID: "first"}, {ID: "second"}}}, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 2}, nil)
	revoked := errors.New("stuck inventory lease revoked")
	calls := 0
	w.WithSafetyGuard612(func(context.Context) error {
		calls++
		if calls == 5 {
			return revoked
		}
		return nil
	})
	if err := w.reconcileStuck(context.Background()); !errors.Is(err, revoked) {
		t.Fatalf("expected revoked lease, got %v (calls %d)", err, calls)
	}
}

func TestWatcher2135StuckInventoryChecksCancellationPerRow(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := NewWatcher(&fakeWatcherStore{stuck: []domain.Claim{{ID: "first"}, {ID: "second"}}}, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 2}, nil)
	calls := 0
	w.WithSafetyGuard612(func(context.Context) error {
		calls++
		if calls == 4 {
			cancel()
		}
		return nil
	})
	if err := w.reconcileStuck(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
