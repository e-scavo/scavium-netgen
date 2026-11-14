package faucet

import (
	"context"
	"math"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestInMemoryAddressHistoryPaginationBoundariesIter37(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	address := common.HexToAddress("0x1234")
	s.claimsByID["one"] = domain.Claim{ID: "one", Address: address}
	for _, offset := range []int{-1, 0, 1, math.MaxInt - 1, math.MaxInt} {
		result, err := s.AddressHistory(context.Background(), address, 100, offset)
		if err != nil {
			t.Fatalf("offset %d: %v", offset, err)
		}
		expected := 0
		if offset <= 0 {
			expected = 1
		}
		if len(result.Claims) != expected {
			t.Fatalf("offset %d: got %d claims, want %d", offset, len(result.Claims), expected)
		}
	}
}
