package chain

import (
	"context"
	"testing"
)

// Iter2127: public and directly invoked watcher entrypoints must fail closed
// when an absent receiver is supplied by integration wiring or recovery code.
func TestWatcher2127NilReceiverFailsClosed(t *testing.T) {
	var w *Watcher
	cases := []struct {
		name string
		call func() error
	}{
		{"run", func() error { return w.Run(context.Background()) }},
		{"receipts", func() error { return w.watchReceipts(context.Background()) }},
		{"reconcile", func() error { return w.reconcileStuck(context.Background()) }},
		{"confirm", func() error { return w.confirmObserved642(context.Background(), "", [32]byte{}, 0, 0) }},
		{"fail", func() error { return w.failObserved642(context.Background(), "", [32]byte{}, "") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); err == nil {
				t.Fatal("nil watcher accepted")
			}
		})
	}
}
