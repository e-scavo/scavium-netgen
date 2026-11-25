package chain

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Iter2453: canceled contenders queued behind the same sender must never
// consume nonce or journal entries, even when all are released concurrently.
func TestSender2453ManyCanceledWaitersAndOneHealthySuccessor(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 210}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	sender.sendMu.Lock()
	const waiters = 32
	var wg sync.WaitGroup
	errorsCh := make(chan error, waiters)
	for i := 0; i < waiters; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		wg.Add(1)
		go func() { defer wg.Done(); _, err := sender.Send(ctx, fakeClaim()); errorsCh <- err }()
		cancel()
	}
	sender.sendMu.Unlock()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("canceled senders hung")
	}
	close(errorsCh)
	for err := range errorsCh {
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled contender: %v", err)
		}
	}
	if client.pendingCalls != 0 || client.sendCalled != 0 || journal.calls != 0 {
		t.Fatalf("canceled contenders reached external boundary: nonce=%d send=%d journal=%d", client.pendingCalls, client.sendCalled, journal.calls)
	}
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("healthy successor: %v", err)
	}
	if client.pendingCalls != 1 || client.sendCalled != 1 || journal.calls != 1 {
		t.Fatalf("healthy successor did not perform exactly one send: nonce=%d send=%d journal=%d", client.pendingCalls, client.sendCalled, journal.calls)
	}
}
