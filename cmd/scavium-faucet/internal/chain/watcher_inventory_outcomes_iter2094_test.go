package chain

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter2094: a store failure during a lease handover cannot mask revoked
// ownership, even when the read returns no inventory at all.
type revokeInventory2094 struct {
	*fakeWatcherStore
	revoke func()
	fail   bool
}

func (s *revokeInventory2094) ListPendingTransactions(ctx context.Context, n int) ([]domain.PendingTx, error) {
	s.revoke()
	if s.fail {
		return nil, errors.New("store unavailable")
	}
	return nil, nil
}
func (s *revokeInventory2094) ListStuckSending(ctx context.Context, d time.Duration, n int) ([]domain.Claim, error) {
	s.revoke()
	if s.fail {
		return nil, errors.New("store unavailable")
	}
	return nil, nil
}
func TestWatcher2094InventoryOwnershipAfterRead(t *testing.T) {
	for _, route := range []string{"pending", "stuck"} {
		for _, fail := range []bool{false, true} {
			t.Run(route+map[bool]string{true: "-failure", false: "-success"}[fail], func(t *testing.T) {
				sentinel := errors.New("lease revoked")
				revoked := false
				store := &revokeInventory2094{fakeWatcherStore: &fakeWatcherStore{}, revoke: func() { revoked = true }, fail: fail}
				w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{BatchSize: 1, StuckTimeout: time.Second}, nil).WithSafetyGuard612(func(context.Context) error {
					if revoked {
						return sentinel
					}
					return nil
				})
				var err error
				if route == "pending" {
					err = w.watchReceipts(context.Background())
				} else {
					err = w.reconcileStuck(context.Background())
				}
				if !errors.Is(err, sentinel) {
					t.Fatalf("expected revoked lease, got %v", err)
				}
			})
		}
	}
}
