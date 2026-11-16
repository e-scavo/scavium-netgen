package chain

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter548: journal callbacks can change the RPC upstream after the pre-journal
// validation, including when the durable write itself succeeds.
type switchingJournal548 struct {
	client   *pendingNonceFixture504
	calls    int
	switchTo int64
}

func (j *switchingJournal548) PrepareSignedTransaction(_ context.Context, _ string, _ common.Hash, _ []byte, _ uint64, _ common.Address, _ int64) error {
	j.calls++
	j.client.fakeClient.chainID = j.switchTo
	return nil
}
func TestLive547PostJournalNetworkSwitchBlocksWithoutBroadcast(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 71}
	journal := &switchingJournal548{client: client, switchTo: 1}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(context.Background(), fakeClaim())
	if !IsSenderBlocked(err) || !strings.Contains(err.Error(), "post-journal chain ID recheck") {
		t.Fatalf("expected durable blocked attempt: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 0 {
		t.Fatalf("unexpected journal/broadcast: %d %d", journal.calls, client.sendCalled)
	}
	if sender.nonceMgr.next != 72 {
		t.Fatalf("nonce was released after durable preparation: %d", sender.nonceMgr.next)
	}
}
func TestLive548NetworkRestorationDoesNotClearDurableLatch(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 81}
	journal := &switchingJournal548{client: client, switchTo: 1}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("initial attempt: %v", err)
	}
	client.fakeClient.chainID = 31337
	sender.nonceMgr.Reset()
	if _, err := sender.Send(context.Background(), fakeClaim()); !IsSenderBlocked(err) {
		t.Fatalf("restored network bypassed latch: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 0 || client.pendingCalls != 1 {
		t.Fatalf("unexpected retry: journal=%d sent=%d pending=%d", journal.calls, client.sendCalled, client.pendingCalls)
	}
}
func TestLive549StablePostJournalNetworkAllowsBroadcast(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 91}
	journal := &switchingJournal548{client: client, switchTo: 31337}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil || tx.Hash == (common.Hash{}) {
		t.Fatalf("stable journal send: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("missing journal/send: %d %d", journal.calls, client.sendCalled)
	}
	if errors.Is(err, context.Canceled) {
		t.Fatal("unexpected cancellation")
	}
}
