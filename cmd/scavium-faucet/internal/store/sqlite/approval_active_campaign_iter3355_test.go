package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A real active campaign approval must capture its actual policy under the
// transaction lock and retain that provenance after the database is reopened.
func TestApproval3355ActiveCampaignApprovalSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "campaign.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	starts, ends := now.Add(-time.Hour), now.Add(time.Hour)
	_, err = s.CreateCampaign(ctx, domain.Campaign{ID: "active-3355", Name: "Active", Scope: domain.CampaignScopePublic, Enabled: true, BudgetWei: big.NewInt(100), StartsAt: &starts, EndsAt: &ends})
	if err != nil {
		t.Fatal(err)
	}
	c := testClaim("campaign-3355")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	c.CampaignID = "active-3355"
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(50), c.CampaignID, big.NewInt(999), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("approve: %v %q", err, reason)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !before.PolicyProvenanceAvailable || !before.CampaignBudgetEnforced || !before.DailyBudgetEnforced || before.CampaignBudgetWei == nil || *before.CampaignBudgetWei != "100" || before.CampaignScope != "public" || before.CampaignStartsAt == nil || before.CampaignEndsAt == nil || before.CampaignUsedBeforeWei == nil || *before.CampaignUsedBeforeWei != "0" {
		t.Fatalf("incomplete active campaign evidence: %+v", before)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	after, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.CampaignBudgetWei == nil || *after.CampaignBudgetWei != "100" || after.ApprovedAtOriginal != before.ApprovedAtOriginal || after.CampaignScope != before.CampaignScope || after.CampaignStartsAt == nil || *after.CampaignStartsAt != *before.CampaignStartsAt {
		t.Fatalf("reopened evidence changed: %+v", after)
	}
}

// Invalid accounting windows must fail before claim insertion, including when
// no effective daily budget exists: the approval snapshot still records them.
func TestApproval3356RejectsInvalidAccountingWindowAtomically(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "windows.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for i, window := range [][2]time.Time{{now, now}, {now.Add(time.Hour), now}, {time.Time{}, now}, {now, time.Time{}}} {
		c := testClaim("invalid-window-3356-" + string(rune('a'+i)))
		c.TokenID = "native"
		c.AmountWei = big.NewInt(2)
		_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, window[0], window[1], nil, "", nil, nil)
		if err != nil || reason != "invalid_budget_window" {
			t.Fatalf("case %d: %v %q", i, err, reason)
		}
		var n int
		if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("case %d persisted claim: %d %v", i, n, err)
		}
	}
}

// A rejected active-campaign approval cannot leave behind a request or an
// approval snapshot. The campaign budget is resolved under the write lock.
func TestApproval3357ActiveCampaignBudgetRejectionLeavesNoEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "reject.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	_, err = s.CreateCampaign(ctx, domain.Campaign{ID: "reject-3357", Name: "Reject", Scope: domain.CampaignScopePublic, Enabled: true, BudgetWei: big.NewInt(1)})
	if err != nil {
		t.Fatal(err)
	}
	c := testClaim("campaign-reject-3357")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	c.CampaignID = "reject-3357"
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, c.CampaignID, big.NewInt(100), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "campaign_budget_exceeded" {
		t.Fatalf("rejection: %v %q", err, reason)
	}
	var requests, snapshots int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&requests); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&snapshots); err != nil {
		t.Fatal(err)
	}
	if requests != 0 || snapshots != 0 {
		t.Fatalf("rejected approval persisted: requests=%d snapshots=%d", requests, snapshots)
	}
}
