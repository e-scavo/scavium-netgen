package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestApproval3353RejectsEnforcementBudgetContradictions(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("consistent-3353")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(20), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create %v %q", err, reason)
	}
	original, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !original.DailyBudgetEnforced {
		t.Fatalf("original %+v %v", original, err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	for _, name := range names {
		if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		column string
		value  any
	}{
		{"daily_budget_enforced_3313", 0}, {"daily_budget_wei", nil}, {"daily_budget_wei", "0"}, {"daily_used_before_3318", nil}, {"campaign_budget_enforced_3313", 1}, {"invitation_redeemed_3313", 1},
	} {
		var old any
		if err := s.db.QueryRowContext(ctx, `SELECT `+tc.column+` FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&old); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET `+tc.column+`=? WHERE claim_id=?`, tc.value, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted contradiction %s=%v", tc.column, tc.value)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET `+tc.column+`=? WHERE claim_id=?`, old, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("restore: %v", err)
	}
}

// Iter3354: verify both branches of a real approval transaction without an
// effective budget, and ensure the evidence survives a physical SQLite restart.
func TestApproval3354NoBudgetEvidenceSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "no-budget.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := testClaim("no-budget-3354")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create %v %q", err, reason)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !before.PolicyProvenanceAvailable || !before.EnforcementBranchesAvailable || before.DailyBudgetEnforced || before.CampaignBudgetEnforced || before.DailyUsedBeforeWei != nil || before.CampaignUsedBeforeWei != nil {
		t.Fatalf("before %+v %v", before, err)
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
	if err != nil || !after.PolicyProvenanceAvailable || after.DailyBudgetEnforced || after.CampaignBudgetEnforced || after.DailyUsedBeforeWei != nil || after.CampaignUsedBeforeWei != nil {
		t.Fatalf("after %+v %v", after, err)
	}
}
