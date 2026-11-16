package chain

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWatcher621RejectsAmbiguousPendingInventoryBeforeRPC(t *testing.T) {
	h := common.HexToHash("0x1234")
	cases := []struct {
		name    string
		pending []domain.PendingTx
		want    string
	}{
		{"empty-claim", []domain.PendingTx{{TxHash: h}}, "empty claim"},
		{"empty-hash", []domain.PendingTx{{ClaimID: "a"}}, "transaction hash"},
		{"duplicate-claim", []domain.PendingTx{{ClaimID: "a", TxHash: h}, {ClaimID: "a", TxHash: common.HexToHash("0x5678")}}, "repeats claim"},
		{"duplicate-hash", []domain.PendingTx{{ClaimID: "a", TxHash: h}, {ClaimID: "b", TxHash: h}}, "reuses transaction hash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &fakeWatcherStore{pending: tc.pending}
			w := NewWatcher(s, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 10}, nil)
			err := w.watchReceipts(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
			if len(s.confirmed) != 0 || len(s.failed) != 0 {
				t.Fatal("unexpected terminal mutation")
			}
		})
	}
}

func TestWatcher621RejectsAmbiguousStuckInventory(t *testing.T) {
	for _, claims := range [][]domain.Claim{{{ID: ""}}, {{ID: "same"}, {ID: "same"}}} {
		w := NewWatcher(&fakeWatcherStore{stuck: claims}, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 10}, nil)
		if err := w.reconcileStuck(context.Background()); err == nil {
			t.Fatal("expected invalid stuck inventory rejection")
		}
	}
}

func TestWatcher621RechecksOwnershipImmediatelyAfterStoreRead(t *testing.T) {
	s := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "a", TxHash: common.HexToHash("0x1234")}}}
	w := NewWatcher(s, &fakeChainForWatcher{}, WatcherConfig{PollInterval: time.Millisecond, BatchSize: 10}, nil)
	w.WithSafetyGuard612(func(context.Context) error { return context.Canceled })
	if err := w.watchReceipts(context.Background()); err == nil {
		t.Fatal("expected ownership rejection")
	}
}
