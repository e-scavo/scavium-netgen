package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3309PreservesAccountingWindowAndLegacyUnknown(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "policy.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	start, end := now.Add(-26*time.Hour), now.Add(2*time.Hour)
	claim := testClaim("policy-window-3309")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(3)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, start, end, big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !before.PolicyProvenanceAvailable || before.BudgetWindowStart == nil || before.BudgetWindowEnd == nil || *before.BudgetWindowStart != formatTime(start) || *before.BudgetWindowEnd != formatTime(end) || before.WalletChallengeVerified {
		t.Fatalf("incorrect approval window: %+v", before)
	}
	legacy := testClaim("policy-legacy-3309")
	legacy.TokenID = "native"
	legacy.AmountWei = big.NewInt(1)
	if _, err := s.CreateClaim(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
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
	if after.BudgetWindowStart == nil || after.BudgetWindowEnd == nil || *after.BudgetWindowStart != *before.BudgetWindowStart || *after.BudgetWindowEnd != *before.BudgetWindowEnd {
		t.Fatalf("window lost after restart: %+v", after)
	}
	old, err := s.InspectHistoricalPolicyEvidence3297(ctx, legacy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if old.PolicyProvenanceAvailable || old.BudgetWindowStart != nil || old.BudgetWindowEnd != nil || old.WalletChallengeVerified {
		t.Fatalf("fabricated legacy evidence: %+v", old)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET budget_window_start_3309='tampered' WHERE claim_id=?`, claim.ID); err == nil {
		t.Fatal("snapshot update allowed")
	}
}

func TestApproval3310SnapshotFailureRollsBackClaim(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "rollback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_3310 BEFORE INSERT ON claim_approval_policy_snapshots_3300 BEGIN SELECT RAISE(ABORT,'reject approval evidence'); END`)
	if err != nil {
		t.Fatal(err)
	}
	claim := testClaim("policy-rollback-3310")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(2)
	now := time.Now().UTC()
	_, _, _, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(20), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err == nil {
		t.Fatal("snapshot failure did not reject claim")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id=?`, claim.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("claim committed without evidence")
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_3310`); err != nil {
		t.Fatal(err)
	}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(20), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("retry: %v %q", err, reason)
	}
	evidence, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil || !evidence.PolicyProvenanceAvailable || evidence.BudgetWindowStart == nil {
		t.Fatalf("retry missing evidence: %+v %v", evidence, err)
	}
}
