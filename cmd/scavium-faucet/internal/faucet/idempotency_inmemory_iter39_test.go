package faucet

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInMemoryIdempotencyRejectsDifferentRequest(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	firstAddress := domain.MustValidateAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	otherAddress := domain.MustValidateAddress("0xde709f2102306220921060314715629080e2fb77")
	original := ClaimRequest{Address: firstAddress, IdempotencyKey: "shared", CampaignID: "campaign-a", InvitationCode: "invite-a"}
	first, err := service.CreateClaim(context.Background(), original)
	if err != nil {
		t.Fatal(err)
	}
	same, err := service.CreateClaim(context.Background(), original)
	if err != nil || same.ID != first.ID {
		t.Fatalf("expected same claim, got %+v, %v", same, err)
	}
	cases := []ClaimRequest{
		{Address: otherAddress, IdempotencyKey: "shared", CampaignID: "campaign-a", InvitationCode: "invite-a"},
		{Address: firstAddress, IdempotencyKey: "shared", CampaignID: "campaign-b", InvitationCode: "invite-a"},
		{Address: firstAddress, IdempotencyKey: "shared", CampaignID: "campaign-a", InvitationCode: "invite-b"},
		{Address: firstAddress, IdempotencyKey: "shared", TokenID: "unknown-token", CampaignID: "campaign-a", InvitationCode: "invite-a"},
	}
	for _, req := range cases {
		if _, err := service.CreateClaim(context.Background(), req); !errors.Is(err, ErrClaimRejected) {
			t.Fatalf("expected idempotency rejection for %+v, got %v", req, err)
		}
	}
}

func TestInMemoryIdempotencyTrimsKey(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	address := domain.MustValidateAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	first, err := service.CreateClaim(context.Background(), ClaimRequest{Address: address, IdempotencyKey: " key "})
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateClaim(context.Background(), ClaimRequest{Address: address, IdempotencyKey: "key"})
	if err != nil || first.ID != second.ID {
		t.Fatalf("expected normalized key reuse: %+v, %v", second, err)
	}
}
