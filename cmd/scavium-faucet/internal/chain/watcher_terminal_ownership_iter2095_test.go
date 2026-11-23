package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Iter2095: lease revocation while a terminal persistence operation is in
// flight must take precedence over both successful and failed store returns.
type terminalRevoke2095 struct {
	*fakeWatcherStore
	revoke func()
	fail   bool
}

func (s *terminalRevoke2095) ConfirmTransaction(ctx context.Context, id string, block, gas uint64) error {
	s.revoke()
	if s.fail {
		return errors.New("store failure")
	}
	return nil
}
func (s *terminalRevoke2095) FailTransaction(ctx context.Context, id, reason string) error {
	s.revoke()
	if s.fail {
		return errors.New("store failure")
	}
	return nil
}
func TestWatcher2095TerminalOwnershipAfterStore(t *testing.T) {
	for _, action := range []string{"confirm", "fail"} {
		for _, fail := range []bool{false, true} {
			t.Run(action+map[bool]string{true: "-failure", false: "-success"}[fail], func(t *testing.T) {
				sentinel := errors.New("lease revoked")
				revoked := false
				store := &terminalRevoke2095{fakeWatcherStore: &fakeWatcherStore{}, revoke: func() { revoked = true }, fail: fail}
				w := NewWatcher(store, &fakeChainForWatcher{}, WatcherConfig{}, nil).WithSafetyGuard612(func(context.Context) error {
					if revoked {
						return sentinel
					}
					return nil
				})
				var err error
				if action == "confirm" {
					err = w.confirmObserved642(context.Background(), "claim", common.HexToHash("0x01"), 10, 21000)
				} else {
					err = w.failObserved642(context.Background(), "claim", common.HexToHash("0x01"), "reverted")
				}
				if !errors.Is(err, sentinel) {
					t.Fatalf("expected revoked lease, got %v", err)
				}
			})
		}
	}
}
