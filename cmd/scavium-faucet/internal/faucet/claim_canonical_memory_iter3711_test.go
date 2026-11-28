package faucet

import (
	"context"
	"errors"
	"testing"
)

func TestClaim3711InMemoryRejectsNoncanonicalIdentity(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  ClaimRequest
	}{
		{"token", ClaimRequest{TokenID: " native"}},
		{"campaign", ClaimRequest{CampaignID: "campaign "}},
		{"invitation", ClaimRequest{InvitationCode: " CODE"}},
		{"whitespace-token", ClaimRequest{TokenID: " "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewInMemoryReadService(testConfig())
			_, err := svc.CreateClaim(context.Background(), tc.req)
			if !errors.Is(err, ErrClaimRejected) {
				t.Fatalf("expected rejected claim, got %v", err)
			}
		})
	}
}
