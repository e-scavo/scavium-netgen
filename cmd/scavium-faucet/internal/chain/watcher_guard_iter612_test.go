package chain

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestWatcher612FailsBeforePollingWhenOwnershipLost(t *testing.T) {
	guardCalls := 0
	w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1}, nil)
	w.WithSafetyGuard612(func(context.Context) error { guardCalls++; return errors.New("lost lock") })
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := w.Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "lost lock") {
		t.Fatalf("expected fail-stop: %v", err)
	}
	if guardCalls != 1 {
		t.Fatalf("expected one guard invocation, got %d", guardCalls)
	}
}

func TestWatcher612SafetyGuardCancellationAndNil(t *testing.T) {
	w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, DefaultWatcherConfig(), nil)
	if err := w.verifySafety612(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.WithSafetyGuard612(func(ctx context.Context) error { return ctx.Err() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := w.verifySafety612(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
}
