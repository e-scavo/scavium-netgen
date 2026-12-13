package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter3469: an invalid negative budget must not become an unlimited budget
// nor produce a historical approval snapshot that the reader cannot verify.
func TestApproval3469RejectsNegativeEffectiveDailyBudget(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("negative-budget-3469")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(-1), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "invalid_daily_budget" {
		t.Fatalf("reason=%q err=%v", reason, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", claim.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("negative budget claim persisted")
	}
	claim.ID = "positive-budget-3469"
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("valid budget reason=%q err=%v", reason, err)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID); err != nil {
		t.Fatal(err)
	}
}
