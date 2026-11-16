package chain

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type journalFailureFixture526 struct {
	calls int
	err   error
}

func (j *journalFailureFixture526) PrepareSignedTransaction(_ context.Context, _ string, _ common.Hash, _ []byte, _ uint64, _ common.Address, _ int64) error {
	j.calls++
	return j.err
}

// Iter526: a journal write error may have occurred after the write committed.
// No transaction may be broadcast and no subsequent payout may be attempted.
func TestJournal526AmbiguousCommitLatchesSender(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337, nonce: 7}, pending: 7}
	journal := &journalFailureFixture526{err: errors.New("commit result unknown")}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !IsSenderBlocked(err) || !strings.Contains(err.Error(), "journal") {
		t.Fatalf("ambiguous journal write must block sender: %v", err)
	}
	if client.sendCalled != 0 || journal.calls != 1 {
		t.Fatalf("unexpected broadcast or journal count: %d %d", client.sendCalled, journal.calls)
	}
	_, err = sender.Send(context.Background(), fakeClaim())
	if !IsSenderBlocked(err) || journal.calls != 1 || client.pendingCalls != 1 {
		t.Fatalf("blocked sender retried RPC/journal: %v calls=%d pending=%d", err, journal.calls, client.pendingCalls)
	}
}

// Iter527: a transient-looking journal error must not be cleared by changing
// journal implementations or by resetting the in-memory nonce manager.
func TestJournal527CannotClearLatchByReplacingJournalOrReset(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 11}
	failed := &journalFailureFixture526{err: context.DeadlineExceeded}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(failed)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("missing blocked deadline evidence: %v", err)
	}
	good := &journalFailureFixture526{}
	sender.SetJournal(good)
	sender.nonceMgr.Reset()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("journal replacement/reset bypassed latch: %v", err)
	}
	if good.calls != 0 || client.sendCalled != 0 {
		t.Fatal("blocked sender performed another write or broadcast")
	}
}

// Iter528: successful durable recording is still allowed to broadcast.
func TestJournal528SuccessfulWritePreservesNormalSend(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 19}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil || tx.Hash == (common.Hash{}) {
		t.Fatalf("valid signed journal payout: %v hash=%s", err, tx.Hash.Hex())
	}
	if journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("normal send missing: journal=%d broadcast=%d", journal.calls, client.sendCalled)
	}
}
