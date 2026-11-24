package chain

import (
	"context"
	"testing"
)

// Iter2144-2145: optional watcher wiring must not panic before Run's
// fail-closed receiver validation can reject an absent instance.
func TestWatcher2144NilReceiverSafetyGuardConfiguration(t *testing.T) {
	var watcher *Watcher
	if got := watcher.WithSafetyGuard612(func(context.Context) error { return nil }); got != nil {
		t.Fatalf("nil watcher configuration returned non-nil instance: %v", got)
	}
	if err := watcher.Run(context.Background()); err == nil {
		t.Fatal("nil watcher Run must fail closed")
	}
}

func TestWatcher2145NilReceiverReceiptFenceConfiguration(t *testing.T) {
	var watcher *Watcher
	if got := watcher.RequireReceiptFence642(); got != nil {
		t.Fatalf("nil watcher receipt fence returned non-nil instance: %v", got)
	}
	if err := watcher.watchReceipts(context.Background()); err == nil {
		t.Fatal("nil watcher polling must fail closed")
	}
}
