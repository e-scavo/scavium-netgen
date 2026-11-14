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

// A Wallet claim must use the same supplied instant for challenge expiry and
// campaign eligibility, rather than mixing it with the machine's wall clock.
func TestWalletClaimCampaignUsesTransactionClockIter56(t *testing.T) {
	for _, tc := range []struct {
		name         string
		starts, ends time.Duration
		wantReason   string
	}{
		{"expired at transaction time", -2 * time.Hour, 30 * time.Minute, "invalid_campaign"},
		{"active at transaction time", 30 * time.Minute, 2 * time.Hour, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			wall := time.Now().UTC().Truncate(time.Second)
			txNow := wall.Add(time.Hour)
			owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
			start, end := wall.Add(tc.starts), wall.Add(tc.ends)
			campaign := domain.Campaign{ID: "iter56-campaign", Name: "Clock boundary", Scope: domain.CampaignScopePublic, Enabled: true, StartsAt: &start, EndsAt: &end, CreatedAt: wall, UpdatedAt: wall}
			if _, err := s.CreateCampaign(ctx, campaign); err != nil {
				t.Fatal(err)
			}
			ch := faucet.WalletChallenge{ID: "iter56-ch", Address: owner, Nonce: "nonce", Message: "message", CreatedAt: wall, ExpiresAt: txNow.Add(time.Hour)}
			if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
				t.Fatal(err)
			}
			claim := domain.Claim{ID: "iter56-claim", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", CampaignID: campaign.ID, AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CreatedAt: txNow, UpdatedAt: txNow}
			day := txNow.Truncate(24 * time.Hour)
			created, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, txNow)
			if err != nil || reason != tc.wantReason {
				t.Fatalf("reason=%q err=%v", reason, err)
			}
			if tc.wantReason != "" {
				if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
					t.Fatalf("rejected claim persisted: %v", err)
				}
				if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, txNow); err != nil {
					t.Fatalf("rejected claim consumed challenge: %v", err)
				}
			} else {
				if created.ID != claim.ID {
					t.Fatalf("unexpected claim: %+v", created)
				}
				if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, txNow); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
					t.Fatalf("successful claim did not consume challenge: %v", err)
				}
			}
		})
	}
}
