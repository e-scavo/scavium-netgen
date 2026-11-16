package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// A signer may run while the RPC provider silently changes its upstream.
type networkSwitchSigner545 struct {
	*fakeSigner
	client   *pendingNonceFixture504
	newChain int64
}

func (s *networkSwitchSigner545) Sign(tx *types.Transaction, chainID int64) (*types.Transaction, error) {
	signed, err := s.fakeSigner.Sign(tx, chainID)
	if err == nil {
		s.client.fakeClient.chainID = s.newChain
	}
	return signed, err
}

func TestLive544NetworkSwitchDuringSigningCannotPersistOrBroadcast(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 31}
	signer := &networkSwitchSigner545{fakeSigner: &fakeSigner{}, client: client, newChain: 1}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "pre-journal chain ID recheck") {
		t.Fatalf("network switch not rejected: %v", err)
	}
	if journal.calls != 0 || client.sendCalled != 0 {
		t.Fatalf("unexpected journal/broadcast: %d %d", journal.calls, client.sendCalled)
	}
}

func TestLive545NetworkRestoredCanSafelyReuseUnbroadcastNonce(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 41}
	signer := &networkSwitchSigner545{fakeSigner: &fakeSigner{}, client: client, newChain: 1}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); err == nil {
		t.Fatal("network switch accepted")
	}
	client.fakeClient.chainID = 31337
	signer.newChain = 31337
	_, err := sender.Send(context.Background(), fakeClaim())
	if err != nil {
		t.Fatalf("restored network: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 || sender.nonceMgr.next != 42 {
		t.Fatalf("unexpected recovery: journal=%d sent=%d next=%d", journal.calls, client.sendCalled, sender.nonceMgr.next)
	}
}

func TestLive546NormalNetworkRecheckAllowsSend(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 51}
	journal := &journalFailureFixture526{}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(journal)
	sender.RequireDurableLiveSafety()
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("stable network: %v", err)
	}
	if journal.calls != 1 || client.sendCalled != 1 {
		t.Fatalf("missing signed journal/broadcast: %d %d", journal.calls, client.sendCalled)
	}
}
