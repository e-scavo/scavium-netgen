package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2486: a pending-nonce RPC may ignore cancellation and return a valid
// nonce after the request has died. The manager must not reserve it and the
// sender must never sign, journal or broadcast. A healthy successor must be
// able to reserve the exact same pending nonce.
type cancelPending2486 struct {
	*pendingNonceFixture504
	cancel          context.CancelFunc
	cancelOnPending bool
}

func (c *cancelPending2486) PendingNonceAt(ctx context.Context, address common.Address) (uint64, error) {
	nonce, err := c.pendingNonceFixture504.PendingNonceAt(ctx, address)
	if c.cancelOnPending {
		c.cancel()
	}
	return nonce, err
}
func TestSender2486CancelledPendingNonceRPCDoesNotReserveOrBroadcast(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &cancelPending2486{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2486}, cancel: cancel, cancelOnPending: true}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(ctx, fakeClaim())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation at pending nonce boundary: %v", err)
	}
	if client.pendingCalls != 1 || journal.calls != 0 || client.sendCalled != 0 {
		t.Fatalf("cancelled request crossed durable/broadcast boundary: pending=%d journal=%d send=%d", client.pendingCalls, journal.calls, client.sendCalled)
	}
	if sender.nonceMgr.seeded || sender.nonceMgr.highWater {
		t.Fatal("cancelled pending RPC reserved a nonce")
	}
	client.cancelOnPending = false
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil {
		t.Fatalf("healthy successor: %v", err)
	}
	if tx.Hash == (common.Hash{}) || client.pendingCalls != 2 || journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("healthy successor did not journal and broadcast once: tx=%+v pending=%d journal=%d send=%d", tx, client.pendingCalls, journal.calls, client.sendCalled)
	}
}
