package admin

import (
	"context"
	"math"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestInMemoryAdminPaginationBoundariesIter37(t *testing.T) {
	s := NewInMemoryAdminService()
	s.AddClaim(domain.Claim{ID: "one"})
	owner := common.HexToAddress("0x0000000000000000000000000000000000000123")
	s.campaigns["one"] = domain.Campaign{ID: "one", OwnerAddress: owner, TokenID: "token"}
	s.dynamicTokens["token"] = domain.FaucetTokenCatalogEntry{ID: "token", OwnerAddress: owner}
	s.tokenRegistrations["one"] = domain.FaucetTokenRegistration{ID: "one"}
	ctx := context.Background()
	for _, offset := range []int{-1, 0, 1, math.MaxInt - 1, math.MaxInt} {
		claims, err := s.ListClaims(ctx, math.MaxInt, offset)
		if err != nil {
			t.Fatalf("claims offset %d: %v", offset, err)
		}
		campaigns, err := s.ListCampaigns(ctx, 500, offset)
		if err != nil {
			t.Fatalf("campaigns offset %d: %v", offset, err)
		}
		regs, err := s.ListTokenRegistrations(ctx, "", 500, offset)
		if err != nil {
			t.Fatalf("registrations offset %d: %v", offset, err)
		}
		owners, err := s.ListOwnerCampaigns(ctx, owner, 500, offset)
		if err != nil {
			t.Fatalf("owner campaigns offset %d: %v", offset, err)
		}
		expected := 0
		if offset <= 0 {
			expected = 1
		}
		if len(claims) != expected || len(campaigns) != expected || len(regs) != expected || len(owners) != expected {
			t.Fatalf("offset %d: got claims=%d campaigns=%d regs=%d owners=%d, want %d", offset, len(claims), len(campaigns), len(regs), len(owners), expected)
		}
	}
}
