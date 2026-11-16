package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestEthSender501MissingDependenciesFailWithoutPanic(t *testing.T) {
	var absent *fakeClient
	cases := []struct {
		name   string
		sender *EthSender
	}{
		{"nil sender", nil},
		{"zero sender", &EthSender{}},
		{"nil client", NewEthSender(nil, &fakeSigner{}, 31337, GasPolicy{})},
		{"typed nil client", NewEthSender(absent, &fakeSigner{}, 31337, GasPolicy{})},
		{"nil signer", NewEthSender(&fakeClient{}, nil, 31337, GasPolicy{})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.sender.Send(context.Background(), fakeClaim())
			if err == nil {
				t.Fatal("missing dependencies accepted")
			}
		})
	}
}

func TestEthSender501InvalidContextBeforeRPC(t *testing.T) {
	client := &fakeClient{chainID: 31337}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	if _, err := sender.Send(nil, fakeClaim()); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := sender.Send(ctx, fakeClaim()); err == nil {
		t.Fatal("cancelled context accepted")
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("invalid context reached RPC")
	}
}

func TestEthSender501ERC20DecimalsBeforeRPC(t *testing.T) {
	for _, decimals := range []int{-1, 256} {
		client := &fakeClient{chainID: 31337}
		sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
		claim := fakeClaim()
		claim.TokenType = domain.TokenTypeERC20
		claim.TokenAddress = common.HexToAddress("0x1234567890123456789012345678901234567890")
		claim.TokenDecimals = decimals
		_, err := sender.Send(context.Background(), claim)
		if err == nil || !strings.Contains(err.Error(), "decimals") {
			t.Fatalf("decimals %d: %v", decimals, err)
		}
		if client.nonceCalls != 0 || client.sendCalled != 0 {
			t.Fatal("invalid metadata reached nonce/broadcast")
		}
	}
}

func TestEthSender501OversizeGasPolicyBeforeRPC(t *testing.T) {
	client := &fakeClient{chainID: 31337}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{MinGasPrice: new(big.Int).Lsh(big.NewInt(1), 256)})
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "gas price") {
		t.Fatalf("expected gas price rejection: %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("oversized gas price reached nonce/broadcast")
	}
}

func TestEthSender501OversizeRPCGasPriceBeforeNonce(t *testing.T) {
	client := &fakeClient{chainID: 31337, gasPrice: new(big.Int).Lsh(big.NewInt(1), 256)}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "gas price") {
		t.Fatalf("expected invalid RPC gas price rejection: %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("oversized RPC gas price reached nonce/broadcast")
	}
}
