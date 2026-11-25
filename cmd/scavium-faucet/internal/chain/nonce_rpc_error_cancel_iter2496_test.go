package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"testing"
)

type pendingErrorCancel2496 struct {
	*pendingNonceFixture504
	cancel context.CancelFunc
	fail   bool
}

func (c *pendingErrorCancel2496) PendingNonceAt(ctx context.Context, a common.Address) (uint64, error) {
	if c.fail {
		c.cancel()
		return 0, errors.New("transport disconnected")
	}
	return c.pendingNonceFixture504.PendingNonceAt(ctx, a)
}

// Iter2496: direct nonce-manager callers must receive the cancellation
// identity, not a transport error, and a failed RPC cannot advance the
// reservation watermark. The next healthy caller must reuse pending state.
func TestNonce2496CancellationOverridesTransportErrorWithoutReservation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &pendingErrorCancel2496{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2496}, cancel: cancel, fail: true}
	nm := NewNonceManager(c, common.HexToAddress("0x0000000000000000000000000000000000000001"))
	nm.RequirePendingNonce()
	if _, err := nm.Next(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation: %v", err)
	}
	if nm.seeded || nm.highWater {
		t.Fatal("failed pending RPC reserved a nonce")
	}
	c.fail = false
	n, err := nm.Next(context.Background())
	if err != nil || n != 2496 {
		t.Fatalf("healthy retry: nonce=%d err=%v", n, err)
	}
}

type latestErrorCancel2497 struct {
	*fakeClient
	cancel context.CancelFunc
	fail   bool
}

func (c *latestErrorCancel2497) NonceAt(ctx context.Context, a common.Address, b *big.Int) (uint64, error) {
	if c.fail {
		c.cancel()
		return 0, errors.New("latest transport disconnected")
	}
	return c.fakeClient.NonceAt(ctx, a, b)
}

// Iter2497: the non-live compatibility path must preserve the same
// cancellation semantics as strict PendingNonceAt, without seeding state.
func TestNonce2497LegacyNonceCancellationOverridesTransportError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &latestErrorCancel2497{fakeClient: &fakeClient{nonce: 97}, cancel: cancel, fail: true}
	nm := NewNonceManager(c, common.Address{})
	if _, err := nm.Next(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	if nm.seeded || nm.highWater {
		t.Fatal("cancelled latest RPC reserved nonce")
	}
	c.fail = false
	n, err := nm.Next(context.Background())
	if err != nil || n != 97 {
		t.Fatalf("healthy retry nonce=%d err=%v", n, err)
	}
}
