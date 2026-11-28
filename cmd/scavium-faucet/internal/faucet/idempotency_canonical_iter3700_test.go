package faucet

import (
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestIdempotency3700ServiceRejectsPaddedReplayIdentity(t *testing.T) {
	address := common.HexToAddress("0x0000000000000000000000000000000000000001")
	original := domain.Claim{Address: address, TokenID: "native", CampaignID: "campaign-1", InvitationCode: "invite-1"}
	base := ClaimRequest{Address: address, TokenID: "native", CampaignID: "campaign-1", InvitationCode: "invite-1"}
	if !idempotentClaimMatchesRequest(original, base, "native") {
		t.Fatal("canonical request rejected")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*ClaimRequest)
	}{
		{"token", func(r *ClaimRequest) { r.TokenID = " native " }},
		{"campaign", func(r *ClaimRequest) { r.CampaignID = " campaign-1 " }},
		{"invitation", func(r *ClaimRequest) { r.InvitationCode = " invite-1 " }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := base
			tc.mutate(&r)
			if idempotentClaimMatchesRequest(original, r, "native") {
				t.Fatal("accepted padded replay identity")
			}
		})
	}
}
