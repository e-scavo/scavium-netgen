package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3313CapturesEnforcementBranchesAndLegacyUnknown(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "approval.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	claim := testClaim("enforced-3313")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(20), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	evidence, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil || !evidence.EnforcementBranchesAvailable || !evidence.DailyBudgetEnforced || evidence.CampaignBudgetEnforced || evidence.InvitationRedeemed {
		t.Fatalf("incorrect enforcement: %+v %v", evidence, err)
	}
	legacy := testClaim("legacy-3313")
	legacy.TokenID = "native"
	legacy.AmountWei = big.NewInt(1)
	if _, err = s.CreateClaim(ctx, legacy); err != nil {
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
	again, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil || !again.EnforcementBranchesAvailable || !again.DailyBudgetEnforced {
		t.Fatalf("restart: %+v %v", again, err)
	}
	old, err := s.InspectHistoricalPolicyEvidence3297(ctx, legacy.ID)
	if err != nil || old.EnforcementBranchesAvailable || old.PolicyProvenanceAvailable {
		t.Fatalf("fabricated legacy: %+v %v", old, err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET daily_budget_enforced_3313=0 WHERE claim_id=?`, claim.ID); err == nil {
		t.Fatal("snapshot update allowed")
	}
}

func TestApproval3314EnforcementSnapshotFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "failure.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_3314 BEFORE INSERT ON claim_approval_policy_snapshots_3300 BEGIN SELECT RAISE(ABORT,'reject'); END`); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("rollback-3314")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(1)
	now := time.Now().UTC()
	_, _, _, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err == nil {
		t.Fatal("expected snapshot insert failure")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id=?`, claim.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("claim committed: %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER reject_3314`); err != nil {
		t.Fatal(err)
	}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("retry: %v %q", err, reason)
	}
}
