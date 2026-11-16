package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestSender541PolicyDetachedFromCaller(t *testing.T) {
	floor := big.NewInt(7)
	client := &fakeClient{chainID: 31337, gasPrice: big.NewInt(1)}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{MinGasPrice: floor})
	floor.SetInt64(900)
	if sender.gasPolicy.MinGasPrice.Cmp(big.NewInt(7)) != 0 {
		t.Fatal("caller changed sender policy")
	}
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatal(err)
	}
}

func TestDryRun542RejectsInvalidPaymentIntent(t *testing.T) {
	sender := NewDryRunSender(common.Address{})
	base := fakeClaim()
	cases := []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"missing ID", func(c *domain.Claim) { c.ID = "" }},
		{"missing recipient", func(c *domain.Claim) { c.Address = common.Address{} }},
		{"unknown token", func(c *domain.Claim) { c.TokenType = "unexpected" }},
		{"ERC20 missing contract", func(c *domain.Claim) { c.TokenType = domain.TokenTypeERC20 }},
		{"ERC20 negative decimals", func(c *domain.Claim) {
			c.TokenType = domain.TokenTypeERC20
			c.TokenAddress = base.Address
			c.TokenDecimals = -1
		}},
		{"ERC20 excessive decimals", func(c *domain.Claim) {
			c.TokenType = domain.TokenTypeERC20
			c.TokenAddress = base.Address
			c.TokenDecimals = 256
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.mutate(&c)
			if _, err := sender.Send(context.Background(), c); err == nil {
				t.Fatal("invalid payment accepted")
			}
		})
	}
}

func TestDryRun543ValidERC20AndNative(t *testing.T) {
	sender := NewDryRunSender(common.Address{})
	native := fakeClaim()
	if _, err := sender.Send(context.Background(), native); err != nil {
		t.Fatal(err)
	}
	token := fakeClaim()
	token.TokenType = domain.TokenTypeERC20
	token.TokenAddress = common.HexToAddress("0x1111111111111111111111111111111111111111")
	token.TokenDecimals = 18
	tx, err := sender.Send(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	if tx.TokenType != domain.TokenTypeERC20 || tx.TokenAddress != token.TokenAddress {
		t.Fatal("token metadata lost")
	}
}
