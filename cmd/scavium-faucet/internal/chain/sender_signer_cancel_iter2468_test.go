package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2468: a remote signer can finish its work after the caller cancels.
// The post-signing chain-ID fence must prevent a journal write or broadcast,
// and a definite pre-journal failure must leave the nonce reusable.
type cancelDuringSign2468 struct {
	*fakeSigner
	cancel context.CancelFunc
}

func (s *cancelDuringSign2468) Sign(tx *types.Transaction, chainID int64) (*types.Transaction, error) {
	signed, err := s.fakeSigner.Sign(tx, chainID)
	s.cancel()
	return signed, err
}
func TestSender2468CancellationDuringSigningNeverPersists(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2468}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	signer := &cancelDuringSign2468{fakeSigner: &fakeSigner{}, cancel: cancel}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(ctx, fakeClaim())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after signer, got %v", err)
	}
	if journal.calls != 0 || client.sendCalled != 0 {
		t.Fatalf("cancelled signer escaped boundary: journal=%d broadcast=%d", journal.calls, client.sendCalled)
	}
	if sender.nonceMgr.next != 2468 {
		t.Fatalf("definite pre-journal cancellation consumed nonce: %d", sender.nonceMgr.next)
	}
	// Iter2469: after a definite pre-journal cancellation, a fresh request may
	// reuse the unbroadcast nonce without leaving a permanent sender latch.
	sender.signer = &fakeSigner{}
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil {
		t.Fatalf("recovery after cancelled signer: %v", err)
	}
	if tx.Hash == ([32]byte{}) || journal.calls != 1 || client.sendCalled != 1 || sender.nonceMgr.next != 2469 {
		t.Fatalf("recovery must broadcast once with original nonce: tx=%s journal=%d sends=%d next=%d", tx.Hash, journal.calls, client.sendCalled, sender.nonceMgr.next)
	}
}

// Iter2470: repeated abandoned remote-signing operations must not consume
// successive nonces or leave an ambiguous journal latch. A later healthy
// operation must still be able to broadcast once.
func TestSender2470RepeatedCancelledSignersRecover(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2470}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	for i := 0; i < 32; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		sender.signer = &cancelDuringSign2468{fakeSigner: &fakeSigner{}, cancel: cancel}
		_, err := sender.Send(ctx, fakeClaim())
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("attempt %d: %v", i, err)
		}
		if journal.calls != 0 || client.sendCalled != 0 || sender.nonceMgr.next != 2470 {
			t.Fatalf("attempt %d changed durable boundary: journal=%d sends=%d nonce=%d", i, journal.calls, client.sendCalled, sender.nonceMgr.next)
		}
	}
	sender.signer = &fakeSigner{}
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("healthy successor: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 || sender.nonceMgr.next != 2471 {
		t.Fatalf("healthy successor did not broadcast exactly once: journal=%d sends=%d nonce=%d", journal.calls, client.sendCalled, sender.nonceMgr.next)
	}
}
