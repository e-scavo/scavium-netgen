package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type pendingCancel2408 struct {
	*fakeClient
	cancel context.CancelFunc
	calls  int
}

func (p *pendingCancel2408) PendingNonceAt(context.Context, common.Address) (uint64, error) {
	p.calls++
	p.cancel()
	return 42, nil
}

func TestNonce2408CancelledPendingReplyNeverReserves(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	p := &pendingCancel2408{fakeClient: &fakeClient{nonce: 2}, cancel: cancel}
	nm := NewNonceManager(p, common.Address{})
	nm.RequirePendingNonce()
	if nonce, err := nm.Next(ctx); nonce != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled reservation nonce=%d err=%v", nonce, err)
	}
	if nm.highWater || nm.seeded || nm.next != 0 || p.fakeClient.nonceCalls != 0 || p.calls != 1 {
		t.Fatalf("state changed after cancellation: %+v", nm)
	}
}
