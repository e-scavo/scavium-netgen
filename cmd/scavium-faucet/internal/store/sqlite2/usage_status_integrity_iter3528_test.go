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

func TestUsage3528RejectsInvalidAndDuplicateStatuses(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "usage-status.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, tc := range []struct {
		name     string
		statuses []domain.ClaimStatus
	}{
		{"unknown", []domain.ClaimStatus{"unknown"}},
		{"duplicate", []domain.ClaimStatus{domain.ClaimStatusQueued, domain.ClaimStatusQueued}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.DailyClaimAmountWeiForToken(ctx, "native", now.Add(-time.Hour), now.Add(time.Hour), tc.statuses)
			if err == nil || !strings.Contains(err.Error(), "status") {
				t.Fatalf("daily usage accepted invalid statuses: %v", err)
			}
			_, err = s.CampaignUsage(ctx, "campaign", tc.statuses)
			if err == nil || !strings.Contains(err.Error(), "status") {
				t.Fatalf("campaign usage accepted invalid statuses: %v", err)
			}
			_, err = claimAmountWeiForCampaign(ctx, s.db, "campaign", tc.statuses)
			if err == nil || !strings.Contains(err.Error(), "status") {
				t.Fatalf("campaign accumulator accepted invalid statuses: %v", err)
			}
		})
	}
	daily, err := s.DailyClaimAmountWeiForToken(ctx, "native", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || daily.Cmp(big.NewInt(0)) != 0 {
		t.Fatalf("valid daily: %v %v", daily, err)
	}
	usage, err := s.CampaignUsage(ctx, "campaign", []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || usage.UsedWei.Cmp(big.NewInt(0)) != 0 {
		t.Fatalf("valid campaign: %v %v", usage.UsedWei, err)
	}
}
