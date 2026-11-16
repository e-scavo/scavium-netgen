package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestLive508RejectsMissingJournalBeforeRPC(t *testing.T) {
	client := &fakeClient{nonce: 9}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(context.Background(), domain.Claim{})
	if err == nil || !strings.Contains(err.Error(), "journal") {
		t.Fatalf("missing journal: %v", err)
	}
	if client.nonceCalls != 0 {
		t.Fatal("nonce consumed without journal")
	}
}

func TestLive509PendingNonceRequiredWithoutLatestFallback(t *testing.T) {
	client := &fakeClient{nonce: 4}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	if _, err := nm.Next(context.Background()); err == nil || !strings.Contains(err.Error(), "pending nonce") {
		t.Fatalf("pending required: %v", err)
	}
	if client.nonceCalls != 0 {
		t.Fatal("confirmed nonce fallback in live mode")
	}
}

func TestLive510PendingNonceRequirementSurvivesReset(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{nonce: 3}, pending: 7}
	nm := NewNonceManager(client, common.Address{})
	nm.RequirePendingNonce()
	n, err := nm.Next(context.Background())
	if err != nil || n != 7 {
		t.Fatalf("first pending nonce %d %v", n, err)
	}
	nm.Reset()
	client.pending = 11
	n, err = nm.Next(context.Background())
	if err != nil || n != 11 || client.nonceCalls != 0 {
		t.Fatalf("reset pending nonce %d %v latest %d", n, err, client.nonceCalls)
	}
}
