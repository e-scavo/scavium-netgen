package chain

import (
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// Iter2118: callers must not be able to bypass the ownership/cancellation
// contract by passing a nil context to any direct watcher entry point.
func TestWatcher2118NilContextFailsClosed(t *testing.T) {
	w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, DefaultWatcherConfig(), nil)
	cases := []struct {
		name string
		run  func() error
	}{
		{"run", func() error { return w.Run(nil) }},
		{"receipts", func() error { return w.watchReceipts(nil) }},
		{"reconciliation", func() error { return w.reconcileStuck(nil) }},
		{"confirm", func() error { return w.confirmObserved642(nil, "claim", common.Hash{}, 1, 1) }},
		{"fail", func() error { return w.failObserved642(nil, "claim", common.Hash{}, "revert") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); err == nil || !strings.Contains(err.Error(), "non-nil context") {
				t.Fatalf("expected fail-closed nil context, got %v", err)
			}
		})
	}
}
