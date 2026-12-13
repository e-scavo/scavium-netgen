package chain

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The ownership guard must remain live while inspecting a fetched batch.
// In particular, a lease revoked after the first row cannot authorize the
// next row's validation or any subsequent RPC calls.
func TestWatcher2131InventoryValidationChecksOwnershipPerRow(t *testing.T) {
	store := &fakeWatcherStore{pending: []domain.PendingTx{
		{ClaimID: "first", TxHash: common.HexToHash("0x01")},
		{ClaimID: "second", TxHash: common.HexToHash("0x02")},
	}}
	w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 2}, nil)
	sentinel := errors.New("lease revoked during inventory validation")
	calls := 0
	w.WithSafetyGuard612(func(context.Context) error {
		calls++
		// The first four calls are the initial preflight and post-inventory
		// checks; fail on the second per-row guard.
		if calls >= 5 {
			return sentinel
		}
		return nil
	})
	err := w.watchReceipts(context.Background())
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected lease rejection, got %v (guard calls %d)", err, calls)
	}
	if calls < 5 {
		t.Fatal(fmt.Sprintf("expected per-row guard checks, got %d", calls))
	}
}

func TestWatcher2132InventoryValidationStopsOnCancellation(t *testing.T) {
	store := &fakeWatcherStore{pending: []domain.PendingTx{
		{ClaimID: "first", TxHash: common.HexToHash("0x11")},
		{ClaimID: "second", TxHash: common.HexToHash("0x12")},
	}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 2}, nil)
	calls := 0
	w.WithSafetyGuard612(func(context.Context) error {
		calls++
		if calls == 4 {
			cancel()
		}
		return nil
	})
	if err := w.watchReceipts(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation during inventory, got %v", err)
	}
}
