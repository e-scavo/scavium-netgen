package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A campaign writer must never account for a trimmed campaign while persisting
// a padded campaign identity, even when both caller fields match each other.
func TestClaim3651RejectsNoncanonicalCampaignIdentity(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "canonical-campaign.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, tc := range []struct{ name, scope, persisted string }{
		{"both padded", " campaign ", " campaign "},
		{"scope padded", " campaign ", "campaign"},
		{"claim padded", "campaign", " campaign "},
		{"whitespace", "  ", "  "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := testClaim("canonical-campaign-3651-" + tc.name)
			claim.TokenID = "native"
			claim.CampaignID = tc.persisted
			claim.AmountWei = big.NewInt(1)
			claim.CreatedAt, claim.UpdatedAt = now, now
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(context.Background(), claim, "scope-3651-"+strings.ReplaceAll(tc.name, " ", "-"), "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), tc.scope, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
			if err != nil || reason != "invalid_campaign" {
				t.Fatalf("reason=%q err=%v", reason, err)
			}
			if _, err := s.GetClaim(context.Background(), claim.ID); err == nil {
				t.Fatal("invalid claim persisted")
			}
		})
	}
	// Iter3652: invalid campaign identities must not consume daily token budget.
	usage, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || usage.Sign() != 0 {
		t.Fatalf("rejected campaign usage=%v err=%v", usage, err)
	}
	valid := testClaim("canonical-campaign-3652-valid")
	valid.TokenID = "native"
	valid.AmountWei = big.NewInt(10)
	valid.CreatedAt, valid.UpdatedAt = now, now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(context.Background(), valid, valid.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("valid write reason=%q err=%v", reason, err)
	}
	usage, err = s.DailyClaimAmountWeiForToken(context.Background(), "native", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || usage.Cmp(big.NewInt(10)) != 0 {
		t.Fatalf("valid write usage=%v err=%v", usage, err)
	}

}
