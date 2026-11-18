package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// acceptedThenUncertain940 models a node which accepted the signed transaction
// but lost its response (or the caller's context) before acknowledging it.
type acceptedThenUncertain940 struct {
	*pendingNonceFixture504
	accepted []common.Hash
	cancel   context.CancelFunc
	result   error
}

func (c *acceptedThenUncertain940) SendTransaction(_ context.Context, tx *types.Transaction) error {
	c.sendCalled++
	c.accepted = append(c.accepted, tx.Hash())
	if c.cancel != nil {
		c.cancel()
	}
	return c.result
}

func TestSender940AcceptedButRPCResponseAmbiguousNeverRebroadcasts(t *testing.T) {
	cases := []struct {
		name   string
		result error
		cancel bool
	}{
		{"timeout-after-accept", context.DeadlineExceeded, false},
		{"disconnect-after-accept", errors.New("connection reset after acceptance"), false},
		{"context-cancel-after-accept", context.Canceled, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			client := &acceptedThenUncertain940{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 47}, result: tc.result}
			if tc.cancel {
				client.cancel = cancel
			}
			journal := &journalFailureFixture526{}
			sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
			sender.SetJournal(journal)
			sender.RequireDurableLiveSafety()
			_, err := sender.Send(ctx, fakeClaim())
			if !IsBroadcastUncertain(err) || !errors.Is(err, tc.result) {
				t.Fatalf("ambiguous accepted RPC must preserve cause: %v", err)
			}
			if journal.calls != 1 || client.sendCalled != 1 || len(client.accepted) != 1 || client.accepted[0] == (common.Hash{}) {
				t.Fatalf("journal=%d sends=%d accepted=%v", journal.calls, client.sendCalled, client.accepted)
			}
			if sender.uncertainHash != client.accepted[0] {
				t.Fatalf("uncertainty hash mismatch: %s != %s", sender.uncertainHash, client.accepted[0])
			}
			if sender.nonceMgr.next != 48 {
				t.Fatalf("ambiguous nonce was released: next=%d", sender.nonceMgr.next)
			}
			_, err = sender.Send(context.Background(), fakeClaim())
			if !IsSenderBlocked(err) && !IsBroadcastUncertain(err) {
				t.Fatalf("second payout not blocked: %v", err)
			}
			if journal.calls != 1 || client.sendCalled != 1 || client.pendingCalls != 1 {
				t.Fatalf("retry reached network: journal=%d sends=%d pending=%d", journal.calls, client.sendCalled, client.pendingCalls)
			}
		})
	}
}

func TestSender940AcknowledgedAcceptancePreservesNormalPath(t *testing.T) {
	client := &acceptedThenUncertain940{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 48}}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil {
		t.Fatalf("acknowledged send: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 || len(client.accepted) != 1 || tx.Hash != client.accepted[0] {
		t.Fatalf("inconsistent acknowledged journal/RPC: journal=%d sends=%d accepted=%v hash=%s", journal.calls, client.sendCalled, client.accepted, tx.Hash)
	}
	if sender.uncertainHash != (common.Hash{}) {
		t.Fatalf("acknowledged send incorrectly marked uncertain: %s", sender.uncertainHash)
	}
}
