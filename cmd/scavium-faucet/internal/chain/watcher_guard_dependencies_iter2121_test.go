package chain

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWatcher2121GuardRejectsCancelledContextAfterGuardReturnsNil(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := &Watcher{safetyGuard: func(context.Context) error { cancel(); return nil }}
	if err := w.verifySafety612(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after guard, got %v", err)
	}
}

func TestWatcher2122DirectPollRejectsMissingDependencies(t *testing.T) {
	w := NewWatcher(nil, nil, DefaultWatcherConfig(), nil)
	if err := w.watchReceipts(context.Background()); err == nil {
		t.Fatal("nil dependencies accepted in receipt poll")
	}
	if err := w.reconcileStuck(context.Background()); err == nil {
		t.Fatal("nil dependencies accepted in stuck poll")
	}
	if err := w.Run(context.Background()); err == nil {
		t.Fatal("nil dependencies accepted in Run")
	}
	var typedNilStore *struct{ domain.WatcherStore }
	w.client = typedNilStore
	if err := w.Run(context.Background()); err == nil {
		t.Fatal("typed nil store accepted in Run")
	}
}
