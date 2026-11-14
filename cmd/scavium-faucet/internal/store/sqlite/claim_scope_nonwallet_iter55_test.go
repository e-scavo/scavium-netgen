package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Both proof-bearing and proofless budget writers must reject mismatched
// accounting scopes before opening the write transaction.
func TestNonWalletClaimRejectsMismatchedAccountingScopeIter55(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	day := now.Truncate(24 * time.Hour)
	claim := domain.Claim{ID: "iter55-scope", Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
	for _, tc := range []struct{ name, tokenID, campaignID, claimCampaign, reason string }{
		{"token mismatch", "OTHER", "", "", "invalid_token"},
		{"empty token", "", "", "", "invalid_token"},
		{"campaign mismatch", "SCV", "campaign-a", "campaign-b", "invalid_campaign"},
		{"campaign omitted", "SCV", "", "campaign-b", "invalid_campaign"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := claim
			candidate.CampaignID = tc.claimCampaign
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, candidate, "", tc.tokenID, day, day.Add(24*time.Hour), nil, tc.campaignID, nil, []domain.ClaimStatus{domain.ClaimStatusReceived})
			if err != nil || reason != tc.reason {
				t.Fatalf("reason=%q err=%v", reason, err)
			}
			if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("unexpected claim: %v", err)
			}
		})
	}
	created, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || reason != "" || created.ID != claim.ID {
		t.Fatalf("valid retry: %+v %q %v", created, reason, err)
	}
}
