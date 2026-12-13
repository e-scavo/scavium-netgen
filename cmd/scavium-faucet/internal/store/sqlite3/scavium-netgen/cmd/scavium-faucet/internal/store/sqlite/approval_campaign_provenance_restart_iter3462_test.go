package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter3462: no-campaign accounting remains absent after closing/reopening
// SQLite, while an actual campaign's independently persisted budget remains.
func TestApproval3462CampaignProvenanceAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "approval.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	campaign := domain.Campaign{ID: "real-3462", Name: "Real", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(20), Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, campaignID string
		callerBudget   *big.Int
	}{{"none-3462", "", big.NewInt(5)}, {"real-claim-3462", campaign.ID, big.NewInt(999)}} {
		c := testClaim(tc.id)
		c.TokenID = "native"
		c.AmountWei = big.NewInt(2)
		c.CampaignID = tc.campaignID
		c.CreatedAt = now
		c.UpdatedAt = now
		if _, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), tc.campaignID, tc.callerBudget, []domain.ClaimStatus{domain.ClaimStatusQueued}); err != nil || reason != "" {
			t.Fatalf("create %s: %v %q", tc.id, err, reason)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	none, err := s.InspectHistoricalPolicyEvidence3297(ctx, "none-3462")
	if err != nil {
		t.Fatal(err)
	}
	if none.CampaignBudgetWei != nil || none.CampaignBudgetEnforced || none.CampaignUsedBeforeWei != nil {
		t.Fatalf("phantom persisted campaign: %+v", none)
	}
	real, err := s.InspectHistoricalPolicyEvidence3297(ctx, "real-claim-3462")
	if err != nil {
		t.Fatal(err)
	}
	if real.CampaignBudgetWei == nil || *real.CampaignBudgetWei != "20" || !real.CampaignBudgetEnforced || real.CampaignUsedBeforeWei == nil {
		t.Fatalf("missing actual campaign budget: %+v", real)
	}
}
