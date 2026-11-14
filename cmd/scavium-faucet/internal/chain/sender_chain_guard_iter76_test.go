package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
)

func TestSenderRejectsRPCNetworkSwitchBeforeNonce(t *testing.T) {
	client := &fakeClient{chainID: 1}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "chain ID mismatch") {
		t.Fatalf("expected network mismatch, got %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatalf("unexpected nonce or broadcast: %d %d", client.nonceCalls, client.sendCalled)
	}
	client.chainID = 31337
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatalf("network recovery should allow send: %v", err)
	}
	if client.sendCalled != 1 {
		t.Fatalf("broadcast count %d", client.sendCalled)
	}
}

func TestSenderBlockedErrorCanBeClassifiedThroughWrapping(t *testing.T) {
	client := &fakeClient{chainID: 31337, sendErr: errors.New("rpc timeout")}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	_, err := sender.Send(context.Background(), fakeClaim())
	if !IsBroadcastUncertain(err) {
		t.Fatalf("expected ambiguous result, got %v", err)
	}
	_, err = sender.Send(context.Background(), fakeClaim())
	if !IsSenderBlocked(err) {
		t.Fatalf("expected blocked sender, got %v", err)
	}
	if client.sendCalled != 1 {
		t.Fatalf("unexpected retry: %d", client.sendCalled)
	}
}

type nilChainIDClient struct{ *fakeClient }

func (c nilChainIDClient) ChainID(context.Context) (*big.Int, error) { return nil, nil }
func TestValidateChainIDRejectsNil(t *testing.T) {
	if err := ValidateChainID(context.Background(), nilChainIDClient{&fakeClient{}}, 31337); err == nil {
		t.Fatal("nil chain ID accepted")
	}
}
