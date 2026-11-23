package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
	"time"
)

// Iter2074: a required receipt-bound persistence contract must fail at startup,
// before any RPC reads or pending claims, not only after a mined receipt arrives.
func TestWatcher2074RequiredReceiptStoreFailsAtStartup(t *testing.T) {
	w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1}, nil).RequireReceiptFence642()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := w.Run(ctx); err == nil || !strings.Contains(err.Error(), "receipt-bound") {
		t.Fatalf("expected startup fail-closed: %v", err)
	}
	if err := w.watchReceipts(ctx); err == nil || !strings.Contains(err.Error(), "receipt-bound") {
		t.Fatalf("expected direct poll fail-closed: %v", err)
	}
}

// Iter2075: an implementation exposing both hash-bound terminal operations
// remains eligible for startup, including an empty pending inventory.
type receiptBoundStore2075 struct{ *fakeWatcherStore }

func (*receiptBoundStore2075) ConfirmObservedTransaction642(context.Context, string, common.Hash, uint64, uint64) error {
	return nil
}
func (*receiptBoundStore2075) FailObservedTransaction642(context.Context, string, common.Hash, string) error {
	return nil
}
func TestWatcher2075ReceiptBoundStoreAccepted(t *testing.T) {
	w := NewWatcher(&receiptBoundStore2075{&fakeWatcherStore{}}, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1}, nil).RequireReceiptFence642()
	if err := w.watchReceipts(context.Background()); err != nil {
		t.Fatalf("valid receipt-bound store rejected: %v", err)
	}
}
