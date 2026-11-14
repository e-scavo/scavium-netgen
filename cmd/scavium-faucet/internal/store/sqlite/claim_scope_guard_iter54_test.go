package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

func TestWalletClaimRejectsMismatchedAccountingScopeIter54(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ch := faucet.WalletChallenge{ID: "iter54-scope-ch", Address: owner, Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	claim := domain.Claim{ID: "iter54-scope", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
	day := now.Truncate(24 * time.Hour)
	cases := []struct{ name, tokenID, campaignID, claimCampaign, reason string }{
		{"different token", "OTHER", "", "", "invalid_token"},
		{"empty token", "", "", "", "invalid_token"},
		{"different campaign", "SCV", "campaign-a", "campaign-b", "invalid_campaign"},
		{"missing campaign", "SCV", "", "campaign-b", "invalid_campaign"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := claim
			candidate.CampaignID = tc.claimCampaign
			_, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, candidate, "", tc.tokenID, day, day.Add(24*time.Hour), nil, tc.campaignID, nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now.Add(time.Minute))
			if err != nil || reason != tc.reason {
				t.Fatalf("reason=%q err=%v", reason, err)
			}
			if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("unexpected claim: %v", err)
			}
			if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, now.Add(time.Minute)); err != nil {
				t.Fatalf("challenge consumed: %v", err)
			}
		})
	}
	// After all invalid attempts, a correctly scoped claim can still consume
	// the same challenge and commit successfully.
	created, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now.Add(time.Minute))
	if err != nil || reason != "" || created.ID != claim.ID {
		t.Fatalf("valid retry: %+v %q %v", created, reason, err)
	}
}
