package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaim4573RejectsWalletChallengeAliasesBeforeWrite(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	for _, id := range []string{" challenge4573", "challenge4573 ", " ", ""} {
		_, _, _, err := s.CreateClaimWithWalletChallenge(context.Background(), domain.Claim{}, "", "token4573", time.Time{}, time.Time{}, nil, "", nil, nil, false, id, time.Now())
		if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
			t.Fatalf("challenge alias %q: %v", id, err)
		}
	}
}

func TestClaim4574RejectsInvitationAliasBeforeWrite(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	for _, invitation := range []string{" invite4574", "invite4574 "} {
		_, _, reason, err := s.CreateClaimWithCatalogBudget(context.Background(), domain.Claim{TokenID: "token4574", InvitationCode: invitation}, "", "token4574", time.Time{}, time.Time{}, nil, "", nil, nil, false)
		if err != nil || reason != "invalid_invitation_code" {
			t.Fatalf("invitation alias %q: reason=%q err=%v", invitation, reason, err)
		}
	}
}

func TestClaim4575DailyBudgetRejectsAccountingAliases(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	cases := []struct {
		claim domain.Claim
		token string
	}{
		{domain.Claim{TokenID: "token4575"}, " token4575"},
		{domain.Claim{TokenID: "token4575", CampaignID: " campaign4575"}, "token4575"},
		{domain.Claim{TokenID: "token4575", InvitationCode: " invite4575"}, "token4575"},
		{domain.Claim{TokenID: " token4575"}, ""},
	}
	for i, tc := range cases {
		_, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, tc.claim, "", tc.token, time.Time{}, time.Time{}, nil, nil)
		if err == nil {
			t.Fatalf("case %d accepted noncanonical identity", i)
		}
	}
}
