package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3304CapturesEligibilityAndWindowAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "eligibility.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	campaign := domain.Campaign{ID: "eligibility-3304", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now, StartsAt: &start, EndsAt: &end}
	_, err = s.CreateCampaign(ctx, campaign)
	if err != nil {
		t.Fatal(err)
	}
	claim := testClaim("eligibility-claim-3304")
	claim.CampaignID = campaign.ID
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(3)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, start, end, big.NewInt(20), campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !before.PolicyProvenanceAvailable || before.EligibilityBranch != "public" || before.CampaignStartsAt == nil || before.CampaignEndsAt == nil || *before.CampaignStartsAt != formatTime(start) || *before.CampaignEndsAt != formatTime(end) {
		t.Fatalf("invalid approval window: %+v", before)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE campaigns SET scope='invite',starts_at=NULL,ends_at=NULL WHERE id=?`, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	after, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.EligibilityBranch != "public" || after.CampaignStartsAt == nil || after.CampaignEndsAt == nil || *after.CampaignStartsAt != *before.CampaignStartsAt || *after.CampaignEndsAt != *before.CampaignEndsAt {
		t.Fatalf("approval evidence changed after restart: %+v", after)
	}
	_, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET eligibility_branch_3304='invite' WHERE claim_id=?`, claim.ID)
	if err == nil {
		t.Fatal("snapshot update allowed")
	}
}

func TestApproval3307NoCampaignAndLegacyEvidenceNotInvented(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	current := testClaim("no-campaign-3307")
	current.TokenID = "native"
	current.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, current, "", current.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	evidence, err := s.InspectHistoricalPolicyEvidence3297(ctx, current.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !evidence.PolicyProvenanceAvailable || evidence.EligibilityBranch != "none" || evidence.CampaignStartsAt != nil || evidence.CampaignEndsAt != nil {
		t.Fatalf("unexpected no-campaign snapshot: %+v", evidence)
	}
	legacy := testClaim("legacy-3307")
	legacy.TokenID = "native"
	legacy.AmountWei = big.NewInt(1)
	if _, err := s.CreateClaim(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	old, err := s.InspectHistoricalPolicyEvidence3297(ctx, legacy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if old.PolicyProvenanceAvailable || old.EligibilityBranch != "" || old.CampaignStartsAt != nil || old.CampaignEndsAt != nil {
		t.Fatalf("fabricated legacy policy: %+v", old)
	}
}
