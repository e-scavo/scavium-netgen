package chain

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// A durable RPC ambiguity must block all concurrently arriving claims on the
// same sender, not merely a sequential retry on the original goroutine.
func TestSender893ParallelClaimsCannotEscapeAmbiguousBroadcast(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337, sendErr: errors.New("provider timeout after acceptance")}, pending: 190}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsBroadcastUncertain(err) {
		t.Fatalf("initial ambiguity: %v", err)
	}
	client.sendErr = nil
	var wg sync.WaitGroup
	errs := make(chan error, 24)
	for i := 0; i < cap(errs); i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := sender.Send(context.Background(), fakeClaim()); errs <- err }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if !IsSenderBlocked(err) {
			t.Fatalf("parallel claim escaped latch: %v", err)
		}
	}
	if client.sendCalled != 1 || journal.calls != 1 || client.pendingCalls != 1 {
		t.Fatalf("parallel retry reached external boundary: send=%d journal=%d pending=%d", client.sendCalled, journal.calls, client.pendingCalls)
	}
}

// An uncertain journal COMMIT likewise prevents concurrent reuse of the nonce
// even if the database returns to service while other workers are waiting.
func TestSender893ParallelClaimsCannotEscapeJournalFailure(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 200}
	journal := &journalFailureFixture526{err: context.DeadlineExceeded}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("initial journal ambiguity: %v", err)
	}
	journal.err = nil
	var wg sync.WaitGroup
	errs := make(chan error, 24)
	for i := 0; i < cap(errs); i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := sender.Send(context.Background(), fakeClaim()); errs <- err }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if !IsSenderBlocked(err) {
			t.Fatalf("parallel claim escaped journal latch: %v", err)
		}
	}
	if client.sendCalled != 0 || journal.calls != 1 || client.pendingCalls != 1 {
		t.Fatalf("parallel retry reached external boundary: send=%d journal=%d pending=%d", client.sendCalled, journal.calls, client.pendingCalls)
	}
}
