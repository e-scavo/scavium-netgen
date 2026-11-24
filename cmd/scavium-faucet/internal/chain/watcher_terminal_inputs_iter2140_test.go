package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"math"
	"strings"
	"testing"
)

// Iter2140-2141: direct terminal observations must not dispatch invalid
// receipt identities or overflowing counters even to permissive legacy stores.
func TestWatcher2140DirectTerminalRejectsInvalidEvidence(t *testing.T) {
	hash := common.HexToHash("0x1234")
	cases := []struct {
		name string
		run  func(*Watcher) error
	}{
		{"confirm-empty-claim", func(w *Watcher) error { return w.confirmObserved642(context.Background(), "", hash, 1, 1) }},
		{"confirm-empty-hash", func(w *Watcher) error {
			return w.confirmObserved642(context.Background(), "claim", common.Hash{}, 1, 1)
		}},
		{"confirm-block-overflow", func(w *Watcher) error {
			return w.confirmObserved642(context.Background(), "claim", hash, uint64(math.MaxInt64)+1, 1)
		}},
		{"confirm-gas-overflow", func(w *Watcher) error {
			return w.confirmObserved642(context.Background(), "claim", hash, 1, uint64(math.MaxInt64)+1)
		}},
		{"fail-empty-claim", func(w *Watcher) error { return w.failObserved642(context.Background(), "", hash, "reverted") }},
		{"fail-empty-hash", func(w *Watcher) error {
			return w.failObserved642(context.Background(), "claim", common.Hash{}, "reverted")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, DefaultWatcherConfig(), nil)
			if err := tc.run(w); err == nil || !strings.Contains(err.Error(), "requires") {
				t.Fatalf("expected invalid evidence rejection, got %v", err)
			}
		})
	}
}
