package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestSender505RequiresClaimIdentityBeforeRPC(t *testing.T) {
	client := &fakeClient{chainID: 31337}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	claim := fakeClaim()
	claim.ID = ""
	if _, err := sender.Send(context.Background(), claim); err == nil || !strings.Contains(err.Error(), "claim ID") {
		t.Fatalf("missing claim identity: %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("invalid claim reached nonce or broadcast")
	}
}

func TestSender506RejectsNativeTotalCostOverflowBeforeNonce(t *testing.T) {
	client := &fakeClient{chainID: 31337, gasPrice: big.NewInt(1)}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	claim := fakeClaim()
	claim.AmountWei = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	_, err := sender.Send(context.Background(), claim)
	if err == nil || !strings.Contains(err.Error(), "uint256") {
		t.Fatalf("cost overflow: %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("overflow reached nonce or broadcast")
	}
}

func TestSender507RejectsERC20GasCostOverflowBeforeNonce(t *testing.T) {
	client := &fakeClient{chainID: 31337, gasPrice: new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	claim := fakeClaim()
	claim.TokenType = domain.TokenTypeERC20
	claim.TokenAddress = claim.Address
	_, err := sender.Send(context.Background(), claim)
	if err == nil || !strings.Contains(err.Error(), "uint256") {
		t.Fatalf("gas overflow: %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("overflow reached nonce or broadcast")
	}
}
