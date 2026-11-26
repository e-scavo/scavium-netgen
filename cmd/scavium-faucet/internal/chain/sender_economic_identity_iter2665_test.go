package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter2665-2666: the sender is a separate production entry point. Its
// preflight must not reinterpret malformed economic identities or identifiers
// even when the worker's queue boundary has been bypassed.
func TestSender2665RejectsNativeERC20MetadataBeforeRPC(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"contract", func(c *domain.Claim) {
			c.TokenAddress = common.HexToAddress("0x0000000000000000000000000000000000000001")
		}},
		{"token-id", func(c *domain.Claim) { c.TokenID = "erc20-asset" }},
		{"decimals", func(c *domain.Claim) { c.TokenDecimals = 18 }},
		{"implicit-native", func(c *domain.Claim) { c.TokenType = ""; c.TokenID = "erc20-asset" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &fakeClient{chainID: 31337}
			sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
			c := fakeClaim()
			c.TokenType = domain.TokenTypeNative
			tc.mutate(&c)
			if _, err := sender.Send(context.Background(), c); err == nil || !strings.Contains(err.Error(), "native claim") {
				t.Fatalf("expected native identity rejection: %v", err)
			}
			if client.nonceCalls != 0 || client.sendCalled != 0 {
				t.Fatal("invalid identity reached nonce or broadcast")
			}
		})
	}
}
func TestSender2666RejectsNoncanonicalClaimIDBeforeRPC(t *testing.T) {
	for _, id := range []string{" ", " claim-1", "claim-1 ", "\tclaim-1\n"} {
		client := &fakeClient{chainID: 31337}
		sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
		c := fakeClaim()
		c.ID = id
		if _, err := sender.Send(context.Background(), c); err == nil {
			t.Fatalf("accepted malformed id %q", id)
		}
		if client.nonceCalls != 0 || client.sendCalled != 0 {
			t.Fatalf("malformed id %q reached network", id)
		}
	}
}
