package chain

import (
	"context"
	"errors"
	"testing"
)

// Iter892 checks the irreversible boundary between durable signed evidence and
// an RPC attempt. An ambiguous commit is not a definite pre-broadcast failure.
func TestSender892JournalCommitUnknownNeverBroadcastsOrReusesNonce(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 150}
	journal := &journalFailureFixture526{err: context.DeadlineExceeded}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("ambiguous journal commit: %v", err)
	}
	if client.sendCalled != 0 || journal.calls != 1 || sender.nonceMgr.next != 151 {
		t.Fatalf("lost durable boundary: sent=%d journal=%d next=%d", client.sendCalled, journal.calls, sender.nonceMgr.next)
	}
	journal.err = nil
	sender.nonceMgr.Reset()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("retry escaped commit-unknown latch: %v", err)
	}
	if client.sendCalled != 0 || journal.calls != 1 || client.pendingCalls != 1 {
		t.Fatalf("unexpected retry: sent=%d journal=%d nonce-reads=%d", client.sendCalled, journal.calls, client.pendingCalls)
	}
}

// A confirmed journal commit followed by cancellation cannot become an RPC
// submission even if a fresh context is provided on the next worker poll.
func TestSender892CancellationAfterDurableCommitCannotRetry(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 160}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	journal := &cancelAfterCommitJournal533{cancel: cancel}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(ctx, fakeClaim()); !IsSenderBlocked(err) || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel after durable commit: %v", err)
	}
	if client.sendCalled != 0 || journal.calls != 1 || sender.nonceMgr.next != 161 {
		t.Fatalf("durable evidence lost: sent=%d journal=%d next=%d", client.sendCalled, journal.calls, sender.nonceMgr.next)
	}
	sender.nonceMgr.Reset()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("retry escaped cancellation latch: %v", err)
	}
	if client.sendCalled != 0 || journal.calls != 1 || client.pendingCalls != 1 {
		t.Fatalf("unexpected retry: sent=%d journal=%d nonce-reads=%d", client.sendCalled, journal.calls, client.pendingCalls)
	}
}

// An RPC error can mean the signed transaction was accepted. Restoring the
// provider must not release the uncertain hash or submit a second payout.
func TestSender892AmbiguousBroadcastCannotRetryAfterProviderRecovers(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337, sendErr: errors.New("timeout after submission")}, pending: 170}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(context.Background(), fakeClaim())
	if !IsBroadcastUncertain(err) || journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("expected one ambiguous submission: %v journal=%d sends=%d", err, journal.calls, client.sendCalled)
	}
	client.sendErr = nil
	sender.nonceMgr.Reset()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("provider recovery escaped uncertainty latch: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 || client.pendingCalls != 1 {
		t.Fatalf("second payout attempted: journal=%d sends=%d nonce-reads=%d", journal.calls, client.sendCalled, client.pendingCalls)
	}
}
