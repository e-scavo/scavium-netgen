package chain

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// Iter529: signed-attempt history must remain bound to the same journal after
// a successful send. Replacing the journal could allow subsequent writes to
// bypass the original durable record.
func TestSender529JournalFrozenAfterSuccessfulSend(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 21}
	original := &journalFailureFixture526{}
	replacement := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(original)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("initial send: %v", err)
	}
	sender.SetJournal(replacement)
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("second send: %v", err)
	}
	if original.calls != 2 || replacement.calls != 0 {
		t.Fatalf("journal switched after send: original=%d replacement=%d", original.calls, replacement.calls)
	}
}

// Iter530: once a send attempt enters the sender boundary, callers cannot
// retroactively change its safety mode or replace an absent journal.
func TestSender530ConfigurationFrozenAfterFailedAttempt(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 22}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); err == nil {
		t.Fatal("expected missing journal rejection")
	}
	journal := &journalFailureFixture526{}
	sender.SetJournal(journal)
	if _, err := sender.Send(context.Background(), fakeClaim()); err == nil {
		t.Fatal("missing journal guard bypassed")
	}
	if journal.calls != 0 || client.sendCalled != 0 {
		t.Fatalf("unexpected write or broadcast: %d %d", journal.calls, client.sendCalled)
	}
}

// Iter531: concurrent attempts to reconfigure a blocked sender must not
// change its journal or lift the ambiguity latch.
func TestSender531ConcurrentJournalReplacementCannotUnblock(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 23}
	failed := &journalFailureFixture526{err: errors.New("unknown commit")}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(failed)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("expected latch: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sender.SetJournal(&journalFailureFixture526{})
			sender.RequireDurableLiveSafety()
		}()
	}
	wg.Wait()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("latch bypassed: %v", err)
	}
	if failed.calls != 1 || client.sendCalled != 0 {
		t.Fatalf("unexpected write or broadcast: %d %d", failed.calls, client.sendCalled)
	}
}
