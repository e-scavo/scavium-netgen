package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Iter2096: the same post-write lease check applies to production's
// receipt-bound interface, not just the legacy test-store fallback.
type boundRevoke2096 struct {
	*fakeWatcherStore
	revoke       func()
	fail         bool
	confirmCalls int
	failCalls    int
}

func (s *boundRevoke2096) ConfirmObservedTransaction642(context.Context, string, common.Hash, uint64, uint64) error {
	s.confirmCalls++
	s.revoke()
	if s.fail {
		return errors.New("durable CAS failed")
	}
	return nil
}
func (s *boundRevoke2096) FailObservedTransaction642(context.Context, string, common.Hash, string) error {
	s.failCalls++
	s.revoke()
	if s.fail {
		return errors.New("durable CAS failed")
	}
	return nil
}
func TestWatcher2096ReceiptBoundOwnershipAfterStore(t *testing.T) {
	for _, action := range []string{"confirm", "fail"} {
		for _, fail := range []bool{false, true} {
			t.Run(action+map[bool]string{true: "-failure", false: "-success"}[fail], func(t *testing.T) {
				sentinel := errors.New("lease revoked")
				revoked := false
				store := &boundRevoke2096{fakeWatcherStore: &fakeWatcherStore{}, revoke: func() { revoked = true }, fail: fail}
				w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{}, nil).RequireReceiptFence642().WithSafetyGuard612(func(context.Context) error {
					if revoked {
						return sentinel
					}
					return nil
				})
				hash := common.HexToHash("0x01")
				var err error
				if action == "confirm" {
					err = w.confirmObserved642(context.Background(), "claim", hash, 10, 21000)
				} else {
					err = w.failObserved642(context.Background(), "claim", hash, "reverted")
				}
				if !errors.Is(err, sentinel) {
					t.Fatalf("expected revoked lease, got %v", err)
				}
				if action == "confirm" && (store.confirmCalls != 1 || store.failCalls != 0) {
					t.Fatalf("wrong bound operations: %+v", store)
				}
				if action == "fail" && (store.failCalls != 1 || store.confirmCalls != 0) {
					t.Fatalf("wrong bound operations: %+v", store)
				}
			})
		}
	}
}
