package chain

import (
	"context"
	"testing"
	"time"
)

func TestWatcher403RejectsInvalidConfiguration(t *testing.T) {
	cases := []struct {
		name  string
		cfg   WatcherConfig
		store bool
		rpc   bool
	}{
		{"nil store", DefaultWatcherConfig(), false, true},
		{"nil chain", DefaultWatcherConfig(), true, false},
		{"zero interval", WatcherConfig{BatchSize: 1}, true, true},
		{"zero batch", WatcherConfig{PollInterval: time.Millisecond}, true, true},
		{"negative stuck timeout", WatcherConfig{PollInterval: time.Millisecond, BatchSize: 1, StuckTimeout: -time.Second}, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var store *fakeWatcherStore
			var rpc *fakeChainForWatcher
			if tc.store {
				store = &fakeWatcherStore{}
			}
			if tc.rpc {
				rpc = &fakeChainForWatcher{}
			}
			// Pass interface values without wrapping a typed nil pointer.
			w := NewWatcher(nil, nil, tc.cfg, nil)
			if store != nil {
				w.client = store
			}
			if rpc != nil {
				w.chain = rpc
			}
			if err := w.Run(context.Background()); err == nil {
				t.Fatal("invalid watcher configuration accepted")
			}
		})
	}
}

func TestWatcher403CanceledContextDoesNotStartPolling(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := NewWatcher(&fakeWatcherStore{}, &fakeChainForWatcher{}, DefaultWatcherConfig(), nil)
	if err := w.Run(ctx); err != nil {
		t.Fatalf("cancelled watcher: %v", err)
	}
}
