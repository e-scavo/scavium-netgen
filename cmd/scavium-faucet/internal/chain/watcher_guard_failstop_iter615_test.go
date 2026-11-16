package chain

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A lost lock inside the receipt batch must escape to Run, rather than being
// logged and silently retried on the next poll.
func TestWatcher615OwnershipLossInsideReceiptBatchStopsRun(t *testing.T) {
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "pending-1"}}}
	w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1}, nil)
	calls := 0
	w.WithSafetyGuard612(func(context.Context) error {
		calls++
		if calls >= 3 {
			return errors.New("receipt ownership revoked")
		}
		return nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := w.Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "receipt ownership revoked") {
		t.Fatalf("expected fail-stop from receipt batch, got %v (calls=%d)", err, calls)
	}
	if calls != 3 {
		t.Fatalf("unexpected guard calls: %d", calls)
	}
	if len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("terminal write after loss of ownership")
	}
}

func TestWatcher615OwnershipLossInsideStuckBatchStopsRun(t *testing.T) {
	store := &fakeWatcherStore{stuck: []domain.Claim{{ID: "stuck-1"}}}
	w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1}, nil)
	calls := 0
	w.WithSafetyGuard612(func(context.Context) error {
		calls++
		if calls >= 4 {
			return errors.New("stuck ownership revoked")
		}
		return nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := w.Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "stuck ownership revoked") {
		t.Fatalf("expected fail-stop from stuck batch, got %v (calls=%d)", err, calls)
	}
	if calls != 4 {
		t.Fatalf("unexpected guard calls: %d", calls)
	}
}
