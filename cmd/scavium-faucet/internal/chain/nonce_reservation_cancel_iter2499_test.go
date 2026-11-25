package chain

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// nthErrContext2499 deterministically models cancellation in the small window
// between reserving a nonce and returning it to a direct manager caller.
type nthErrContext2499 struct {
	context.Context
	mu       sync.Mutex
	checks   int
	cancelAt int
}

func (c *nthErrContext2499) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checks++
	if c.checks >= c.cancelAt {
		return context.Canceled
	}
	return nil
}

func TestNonce2499CancelAtReservationCommitRollsBack(t *testing.T) {
	for _, tc := range []struct {
		name   string
		strict bool
	}{
		{"compatibility", false}, {"live-pending", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337, nonce: 45}, pending: 45}
			nm := NewNonceManager(c, common.HexToAddress("0x0000000000000000000000000000000000000001"))
			if tc.strict {
				nm.RequirePendingNonce()
			}
			// Next checks Err before RPC, after RPC, and before committing
			// the reservation. The fourth check is the new commit boundary.
			ctx := &nthErrContext2499{Context: context.Background(), cancelAt: 4}
			if _, err := nm.Next(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("reservation cancellation: %v (checks=%d)", err, ctx.checks)
			}
			if nm.next != 45 || nm.highWater {
				t.Fatalf("cancelled reservation consumed nonce: next=%d highWater=%v", nm.next, nm.highWater)
			}
			nonce, err := nm.Next(context.Background())
			if err != nil || nonce != 45 {
				t.Fatalf("retry nonce=%d err=%v", nonce, err)
			}
		})
	}
}

// Iter2500: cancellation of a later reservation must preserve the already
// allocated high-water mark. A subsequent caller must receive the next nonce,
// never a duplicate of the first reservation or a skipped nonce.
func TestNonce2500CancelLaterReservationPreservesHighWater(t *testing.T) {
	c := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 80}
	nm := NewNonceManager(c, common.HexToAddress("0x0000000000000000000000000000000000000001"))
	nm.RequirePendingNonce()
	first, err := nm.Next(context.Background())
	if err != nil || first != 80 {
		t.Fatalf("initial reservation=%d err=%v", first, err)
	}
	ctx := &nthErrContext2499{Context: context.Background(), cancelAt: 4}
	if _, err := nm.Next(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if nm.next != 81 || !nm.highWater {
		t.Fatalf("high water lost: next=%d highWater=%v", nm.next, nm.highWater)
	}
	second, err := nm.Next(context.Background())
	if err != nil || second != 81 {
		t.Fatalf("recovered reservation=%d err=%v", second, err)
	}
}
