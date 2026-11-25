package chain

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Iter2452: cancellation while waiting for sendMu must not reach any external
// RPC, signer, journal, or nonce reservation after the lock is released.
func TestSender2452CancellationDuringSerializedWait(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 77}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	sender.sendMu.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := sender.Send(ctx, fakeClaim()); done <- err }()
	// The lock is held, so the sender cannot perform work until it is released.
	cancel()
	sender.sendMu.Unlock()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("wanted cancellation: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("sender did not return after cancellation")
	}
	if client.pendingCalls != 0 || client.sendCalled != 0 || journal.calls != 0 || sender.configurationFrozen {
		t.Fatalf("cancelled waiter touched sender state: pending=%d send=%d journal=%d frozen=%v", client.pendingCalls, client.sendCalled, journal.calls, sender.configurationFrozen)
	}
	// A later healthy request must still be able to use the same sender.
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("healthy successor: %v", err)
	}
	if client.sendCalled != 1 || journal.calls != 1 {
		t.Fatalf("healthy successor: send=%d journal=%d", client.sendCalled, journal.calls)
	}
}
