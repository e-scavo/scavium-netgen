package faucet

import (
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestIdempotencyOmittedTokenMustMatchConfiguredDefault(t *testing.T) {
	address := common.HexToAddress("0x0000000000000000000000000000000000000001")
	existing := domain.Claim{Address: address, TokenID: "other"}
	request := ClaimRequest{Address: address}
	if idempotentClaimMatchesRequest(existing, request, "native") {
		t.Fatal("omitted token must not match a nondefault token")
	}
	existing.TokenID = "native"
	if !idempotentClaimMatchesRequest(existing, request, "native") {
		t.Fatal("omitted token must match the configured default token")
	}
	request.TokenID = "other"
	if idempotentClaimMatchesRequest(existing, request, "native") {
		t.Fatal("explicit different token must be rejected")
	}
}
