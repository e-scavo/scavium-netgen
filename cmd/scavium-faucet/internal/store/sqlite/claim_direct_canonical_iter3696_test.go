package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3696DirectWriterRejectsNoncanonicalAccountingIdentities(t *testing.T) {
	for _, tc := range []struct{ name, token, campaign string }{
		{"padded token", " native ", ""},
		{"padded campaign", "native", " campaign "},
		{"both padded", " native ", " campaign "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			claim := testClaim("direct-3696")
			claim.TokenID = tc.token
			claim.CampaignID = tc.campaign
			claim.AmountWei = big.NewInt(4)
			claim.Status = domain.ClaimStatusQueued
			if _, err := s.CreateClaimWithIdempotency(context.Background(), claim, "direct-3696-key"); err == nil {
				t.Fatal("accepted noncanonical accounting identity")
			}
			if _, err := s.GetClaim(context.Background(), claim.ID); err == nil {
				t.Fatal("rejected claim persisted")
			}
			start := time.Now().UTC().Truncate(24 * time.Hour)
			used, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", start, start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
			if err != nil || used.Sign() != 0 {
				t.Fatalf("used=%v err=%v", used, err)
			}
		})
	}
}

func TestClaim3697DirectWriterRejectsPaddedReplayWithoutMutatingOriginal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	original := testClaim("direct-3697-original")
	original.TokenID = "native"
	original.CampaignID = "campaign"
	original.AmountWei = big.NewInt(4)
	original.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaimWithIdempotency(ctx, original, "direct-3697-key"); err != nil {
		t.Fatal(err)
	}
	replay := original
	replay.ID = "direct-3697-replay"
	replay.TokenID = " native "
	if _, err := s.CreateClaimWithIdempotency(ctx, replay, "direct-3697-key"); err == nil {
		t.Fatal("accepted padded replay")
	}
	stored, err := s.GetClaim(ctx, original.ID)
	if err != nil || stored.TokenID != "native" || stored.CampaignID != "campaign" {
		t.Fatalf("original=%+v err=%v", stored, err)
	}
	if _, err := s.GetClaim(ctx, replay.ID); err == nil {
		t.Fatal("replay persisted")
	}
}
