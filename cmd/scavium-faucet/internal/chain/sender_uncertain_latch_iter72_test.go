package chain

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// An ambiguous broadcast must block subsequent claims, even on later worker polls.
func TestSenderBlocksFurtherBroadcastsAfterUncertainRPC(t *testing.T) {
	client := &fakeClient{chainID: 31337, nonce: 4, sendErr: errors.New("rpc timeout after submission")}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	_, err := sender.Send(context.Background(), fakeClaim())
	if !IsBroadcastUncertain(err) {
		t.Fatalf("expected uncertain broadcast, got %v", err)
	}
	if client.sendCalled != 1 {
		t.Fatalf("first broadcasts = %d", client.sendCalled)
	}
	client.sendErr = nil
	_, err = sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "pending reconciliation") {
		t.Fatalf("expected reconciliation gate, got %v", err)
	}
	if client.sendCalled != 1 {
		t.Fatalf("unexpected second broadcast: %d", client.sendCalled)
	}
	if client.nonceCalls != 1 {
		t.Fatalf("unexpected nonce re-seed: %d", client.nonceCalls)
	}
}
