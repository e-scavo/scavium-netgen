package chain

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2142-2143: deliberately violate the store's documented limit contract.
// Neither the receipt path nor diagnostic recovery may consume an unbounded
// inventory even if a legacy or faulty adapter ignores the requested limit.
type oversizedWatcherInventory2142 struct{ fakeWatcherStore }

func (s *oversizedWatcherInventory2142) ListPendingTransactions(context.Context, int) ([]domain.PendingTx, error) {
	return []domain.PendingTx{{ClaimID: "one"}, {ClaimID: "two"}}, nil
}
func (s *oversizedWatcherInventory2142) ListStuckSending(context.Context, time.Duration, int) ([]domain.Claim, error) {
	return []domain.Claim{{ID: "one"}, {ID: "two"}}, nil
}

func TestWatcher2142RejectsOversizedPendingInventory(t *testing.T) {
	store := &oversizedWatcherInventory2142{}
	w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 1}, nil)
	if err := w.watchReceipts(context.Background()); err == nil || !strings.Contains(err.Error(), "exceeds configured batch size") {
		t.Fatalf("oversized pending inventory must fail closed: %v", err)
	}
	if len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("oversized inventory caused terminal writes")
	}
}
func TestWatcher2143RejectsOversizedStuckInventory(t *testing.T) {
	store := &oversizedWatcherInventory2142{}
	w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 1}, nil)
	if err := w.reconcileStuck(context.Background()); err == nil || !strings.Contains(err.Error(), "exceeds configured batch size") {
		t.Fatalf("oversized stuck inventory must fail closed: %v", err)
	}
}
