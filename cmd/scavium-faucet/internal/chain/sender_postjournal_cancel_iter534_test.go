package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type cancelAfterCommitJournal533 struct {
	cancel context.CancelFunc
	calls  int
}

func (j *cancelAfterCommitJournal533) PrepareSignedTransaction(_ context.Context, _ string, _ common.Hash, _ []byte, _ uint64, _ common.Address, _ int64) error {
	j.calls++
	j.cancel()
	return nil
}

// Iter533: a successful commit followed by cancellation must not reach RPC,
// release the nonce, or permit another payout from this sender.
func TestSender533CancelAfterJournalCommitFailsClosed(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 30}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	journal := &cancelAfterCommitJournal533{cancel: cancel}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(ctx, fakeClaim())
	if !IsSenderBlocked(err) || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected blocked cancellation: %v", err)
	}
	if client.sendCalled != 0 || journal.calls != 1 {
		t.Fatalf("unexpected broadcast or journal writes: %d %d", client.sendCalled, journal.calls)
	}
	if sender.nonceMgr.next != 31 {
		t.Fatalf("nonce must remain reserved, got %d", sender.nonceMgr.next)
	}
	_, err = sender.Send(context.Background(), fakeClaim())
	if !IsSenderBlocked(err) || client.pendingCalls != 1 || journal.calls != 1 {
		t.Fatalf("blocked sender retried: %v", err)
	}
}

// Iter534: ordinary successful journal writes continue to broadcast, and
// cancellation before the journal remains an unbroadcast safe release.
func TestSender534SuccessfulJournalStillBroadcasts(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 31}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("normal send: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("normal journal/send mismatch: %d %d", journal.calls, client.sendCalled)
	}
}
