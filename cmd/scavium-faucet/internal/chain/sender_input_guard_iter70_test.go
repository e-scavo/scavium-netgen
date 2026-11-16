package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// These failures must happen before the sender touches its RPC client or signer.
func TestEthSenderRejectsMalformedClaimsBeforeRPC(t *testing.T) {
	valid := domain.Claim{ID: "invalid-claim-70", Address: common.HexToAddress("0x1234567890123456789012345678901234567890"), AmountWei: big.NewInt(1)}
	cases := []struct {
		name   string
		mutate func(*domain.Claim)
		want   string
	}{
		{"nil amount", func(c *domain.Claim) { c.AmountWei = nil }, "amount"},
		{"zero amount", func(c *domain.Claim) { c.AmountWei = big.NewInt(0) }, "amount"},
		{"negative amount", func(c *domain.Claim) { c.AmountWei = big.NewInt(-1) }, "amount"},
		{"overflow uint256", func(c *domain.Claim) { c.AmountWei = new(big.Int).Lsh(big.NewInt(1), 256) }, "uint256"},
		{"zero recipient", func(c *domain.Claim) { c.Address = common.Address{} }, "recipient"},
		{"unknown token type", func(c *domain.Claim) { c.TokenType = domain.TokenType("unexpected") }, "token type"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claim := valid
			tc.mutate(&claim)
			sender := NewEthSender(&fakeClient{chainID: 31337}, &fakeSigner{}, 31337, GasPolicy{}) // Valid dependencies; malformed claim must short-circuit before RPC.
			_, err := sender.Send(context.Background(), claim)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
		})
	}
}
