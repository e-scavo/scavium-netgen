package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

type cancelErrorSigner2493 struct {
	*fakeSigner
	cancel       context.CancelFunc
	returnsError bool
}

func (s *cancelErrorSigner2493) Sign(tx *types.Transaction, chainID int64) (*types.Transaction, error) {
	s.cancel()
	if s.returnsError {
		return nil, errors.New("remote signer transport failure")
	}
	return nil, nil
}
func TestSender2493CancelledSignerErrorPrecedenceAndRecovery(t *testing.T) {
	for _, transportError := range []bool{false, true} {
		client := &countChainAfterSign2478{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2493}}
		ctx, cancel := context.WithCancel(context.Background())
		sender := NewEthSender(client, &cancelErrorSigner2493{fakeSigner: &fakeSigner{}, cancel: cancel, returnsError: transportError}, 31337, GasPolicy{})
		journal := &journalFailureFixture526{}
		sender.SetJournal(journal)
		sender.RequireDurableLiveSafety()
		_, err := sender.Send(ctx, fakeClaim())
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("transportError=%v expected cancellation: %v", transportError, err)
		}
		if client.chainCalls != 1 || journal.calls != 0 || client.sendCalled != 0 || sender.nonceMgr.next != 2493 {
			t.Fatalf("transportError=%v crossed boundary: chain=%d journal=%d send=%d nonce=%d", transportError, client.chainCalls, journal.calls, client.sendCalled, sender.nonceMgr.next)
		}
		sender.signer = &fakeSigner{}
		if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
			t.Fatalf("successor: %v", err)
		}
		if client.chainCalls != 4 || journal.calls != 1 || client.sendCalled != 1 {
			t.Fatalf("successor chain=%d journal=%d send=%d", client.chainCalls, journal.calls, client.sendCalled)
		}
		cancel()
	}
}
