package chain

import (
	"context"
	"strings"
	"testing"
)

// Iter2138-2139: the public Run loop validates configuration, but direct
// recovery entrypoints must fail closed independently before store access.
func TestWatcher2138DirectPollingRejectsInvalidBatch(t *testing.T) {
	for _, batch := range []int{0, -1} {
		w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, WatcherConfig{BatchSize: batch}, nil)
		if err := w.watchReceipts(context.Background()); err == nil || !strings.Contains(err.Error(), "positive batch size") {
			t.Fatalf("batch=%d err=%v", batch, err)
		}
	}
}

func TestWatcher2139DirectStuckInspectionRejectsInvalidConfiguration(t *testing.T) {
	for _, cfg := range []WatcherConfig{{BatchSize: 0}, {BatchSize: -1}, {BatchSize: 1, StuckTimeout: -1}} {
		w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, cfg, nil)
		if err := w.reconcileStuck(context.Background()); err == nil || !strings.Contains(err.Error(), "positive batch size") {
			t.Fatalf("cfg=%+v err=%v", cfg, err)
		}
	}
}
