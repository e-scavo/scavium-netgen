package faucet

import (
	"context"
	"errors"
	"testing"
)

// A malformed identity must be rejected before touching any store or policy.
func TestClaim3702RejectsNoncanonicalIdentityBeforeSideEffects(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  ClaimRequest
	}{
		{"token", ClaimRequest{TokenID: " SCV"}},
		{"campaign", ClaimRequest{CampaignID: "campaign "}},
		{"invitation", ClaimRequest{InvitationCode: " CODE"}},
		{"whitespace-token", ClaimRequest{TokenID: " "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &PersistentReadService{}
			_, err := svc.CreateClaim(context.Background(), tc.req)
			if !errors.Is(err, ErrClaimRejected) {
				t.Fatalf("expected rejected claim, got %v", err)
			}
		})
	}
}
