package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2488: a remote signer may return its correct account after invalidating
// the caller's context. The sender must not proceed into any chain RPC,
// journal or broadcast, and must remain usable for a subsequent live request.
type cancelAddressSigner2488 struct {
	base            fakeSigner
	cancel          context.CancelFunc
	cancelOnAddress bool
}

func (s *cancelAddressSigner2488) Address() common.Address {
	address := s.base.Address()
	if s.cancelOnAddress {
		s.cancel()
	}
	return address
}
func (s *cancelAddressSigner2488) Sign(tx *types.Transaction, chainID int64) (*types.Transaction, error) {
	return s.base.Sign(tx, chainID)
}
func TestSender2488CancelledIdentityDoesNotContactRPC(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signer := &cancelAddressSigner2488{cancel: cancel, cancelOnAddress: true}
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2488}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(ctx, fakeClaim())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled identity lookup: %v", err)
	}
	if client.pendingCalls != 0 || client.sendCalled != 0 || journal.calls != 0 || sender.nonceMgr.seeded {
		t.Fatalf("cancelled identity crossed safety boundary: pending=%d send=%d journal=%d seeded=%v", client.pendingCalls, client.sendCalled, journal.calls, sender.nonceMgr.seeded)
	}
	signer.cancelOnAddress = false
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil {
		t.Fatalf("healthy successor: %v", err)
	}
	if tx.Hash == (common.Hash{}) || client.pendingCalls != 1 || client.sendCalled != 1 || journal.calls != 1 {
		t.Fatalf("healthy successor failed: tx=%+v pending=%d send=%d journal=%d", tx, client.pendingCalls, client.sendCalled, journal.calls)
	}
}
