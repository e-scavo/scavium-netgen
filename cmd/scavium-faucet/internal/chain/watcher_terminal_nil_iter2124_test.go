package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2124: direct terminal helpers must fail closed instead of dispatching
// through an absent store. Both success and failure paths are covered.
func TestWatcherTerminal2124MissingStore(t *testing.T) {
	w := NewWatcher(nil, nil, DefaultWatcherConfig(), nil)
	cases := []struct {
		name string
		run  func() error
	}{
		{"confirm", func() error {
			return w.confirmObserved642(context.Background(), "claim", common.HexToHash("0x1"), 1, 21000)
		}},
		{"fail", func() error {
			return w.failObserved642(context.Background(), "claim", common.HexToHash("0x1"), "reverted")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()
			if err == nil || !strings.Contains(err.Error(), "requires a store") {
				t.Fatalf("expected fail-closed missing store, got %v", err)
			}
		})
	}
}

// Iter2125: a typed-nil store is a non-nil interface. Both direct terminal
// paths must reject it before the legacy or receipt-bound dispatch.
func TestWatcherTerminal2125TypedNilStore(t *testing.T) {
	var missing *fakeWatcherStore
	w := NewWatcher(missing, nil, DefaultWatcherConfig(), nil)
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"confirm", func() error {
			return w.confirmObserved642(context.Background(), "claim", common.HexToHash("0x1"), 1, 21000)
		}},
		{"fail", func() error {
			return w.failObserved642(context.Background(), "claim", common.HexToHash("0x1"), "reverted")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()
			if err == nil || !strings.Contains(err.Error(), "requires a store") {
				t.Fatalf("expected typed-nil rejection, got %v", err)
			}
		})
	}
}
