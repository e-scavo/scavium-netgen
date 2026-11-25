package chain

import (
	"context"
	"errors"
	"testing"
)

// Iter2481: the provider can accept a signed transaction and return nil while
// cancelling the caller. This is a lost caller acknowledgement, not permission
// to reuse the nonce or report a completed send to a cancelled worker.
func TestSender2481NilRPCResponseAfterCancellationFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := &acceptedThenUncertain940{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2481}, cancel: cancel}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(ctx, fakeClaim())
	if !IsBroadcastUncertain(err) || !errors.Is(err, context.Canceled) {
		t.Fatalf("accepted then cancelled must be uncertain: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 || len(client.accepted) != 1 || sender.uncertainHash != client.accepted[0] || sender.nonceMgr.next != 2482 {
		t.Fatalf("lost acknowledgement discarded evidence: journal=%d sends=%d accepted=%v hash=%s next=%d", journal.calls, client.sendCalled, client.accepted, sender.uncertainHash, sender.nonceMgr.next)
	}
	_, err = sender.Send(context.Background(), fakeClaim())
	if !IsSenderBlocked(err) || journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("successor retransmitted uncertain payout: %v", err)
	}
}
