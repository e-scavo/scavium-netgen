package faucet

import (
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestIdempotentClaimMatchesFullPayoutIdentityIter58(t *testing.T) {
	base := domain.Claim{
		Address: common.HexToAddress("0x1111111111111111111111111111111111111111"),
		TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(100),
		TokenDecimals: 18, CampaignID: "campaign", InvitationCode: "invite",
	}
	if !idempotentClaimMatchesClaim(base, base) {
		t.Fatal("identical payout rejected")
	}
	tests := []struct {
		name   string
		change func(*domain.Claim)
	}{
		{"amount", func(c *domain.Claim) { c.AmountWei = big.NewInt(101) }},
		{"nil amount", func(c *domain.Claim) { c.AmountWei = nil }},
		{"decimals", func(c *domain.Claim) { c.TokenDecimals = 6 }},
		{"token type", func(c *domain.Claim) { c.TokenType = domain.TokenType("erc20") }},
		{"token address", func(c *domain.Claim) {
			c.TokenAddress = common.HexToAddress("0x2222222222222222222222222222222222222222")
		}},
		{"campaign", func(c *domain.Claim) { c.CampaignID = "other" }},
		{"invitation", func(c *domain.Claim) { c.InvitationCode = "other" }},
		{"owner", func(c *domain.Claim) { c.Address = common.HexToAddress("0x3333333333333333333333333333333333333333") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			modified := base
			tc.change(&modified)
			if idempotentClaimMatchesClaim(base, modified) {
				t.Fatal("different payout accepted as idempotent")
			}
		})
	}
	nilAmount := base
	nilAmount.AmountWei = nil
	if !idempotentClaimMatchesClaim(nilAmount, nilAmount) {
		t.Fatal("identical nil amounts rejected")
	}
}

// Iter1888: match the SQLite writer's normalized nil/zero identity without
// weakening the strict comparison for nonzero payouts.
func TestIdempotentClaimMatchesNormalizedZero1888(t *testing.T) {
	base := domain.Claim{Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), TokenID: "SCV"}
	zero := base
	zero.AmountWei = big.NewInt(0)
	positive := base
	positive.AmountWei = big.NewInt(1)
	for _, pair := range [][2]domain.Claim{{base, zero}, {zero, base}, {base, base}, {zero, zero}} {
		if !idempotentClaimMatchesClaim(pair[0], pair[1]) {
			t.Fatalf("zero payout representation mismatch: %+v", pair)
		}
	}
	for _, pair := range [][2]domain.Claim{{base, positive}, {positive, base}, {zero, positive}, {positive, zero}} {
		if idempotentClaimMatchesClaim(pair[0], pair[1]) {
			t.Fatalf("nonzero payout identity conflated: %+v", pair)
		}
	}
}
