package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"
)

// Iter2478: a remote signer can cancel after producing a valid signature.
// The cancelled operation must not perform the second network ChainID RPC.
type countChainAfterSign2478 struct {
	*pendingNonceFixture504
	chainCalls int
}

func (c *countChainAfterSign2478) ChainID(ctx context.Context) (*big.Int, error) {
	c.chainCalls++
	return c.pendingNonceFixture504.ChainID(ctx)
}
func TestSender2478CancelledSignerAvoidsPostSignRPC(t *testing.T) {
	client := &countChainAfterSign2478{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2478}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sender := NewEthSender(client, &cancelDuringSign2468{fakeSigner: &fakeSigner{}, cancel: cancel}, 31337, GasPolicy{})
	journal := &journalFailureFixture526{}
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(ctx, fakeClaim())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	if client.chainCalls != 1 || journal.calls != 0 || client.sendCalled != 0 || sender.nonceMgr.next != 2478 {
		t.Fatalf("cancelled signing crossed boundary: chain=%d journal=%d send=%d nonce=%d", client.chainCalls, journal.calls, client.sendCalled, sender.nonceMgr.next)
	}
	sender.signer = &fakeSigner{}
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("successor: %v", err)
	}
	if client.chainCalls != 4 || journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("successor chain=%d journal=%d send=%d", client.chainCalls, journal.calls, client.sendCalled)
	}
}
