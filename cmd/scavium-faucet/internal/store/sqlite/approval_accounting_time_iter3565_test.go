package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A historical CreatedAt must not let an approved request escape its approval-day cap.
// The approval snapshot is immutable accounting evidence; legacy rows without one
// retain CreatedAt semantics.
func TestClaim3565ApprovalTimestampAccounting(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval-time.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	first := testClaim("accounting-3565-a")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(7)
	first.CreatedAt = now.Add(-48 * time.Hour)
	first.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, first, "accounting-3565-a", first.TokenID, start, end, big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("first approval: reason=%q err=%v", reason, err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("approval-time usage: %v %v", used, err)
	}
	second := testClaim("accounting-3565-b")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(4)
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, second, "accounting-3565-b", second.TokenID, start, end, big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "daily_budget_exceeded" {
		t.Fatalf("second must exceed: reason=%q err=%v", reason, err)
	}
	// The old historical CreatedAt remains available for audit without changing usage.
	saved, err := s.GetClaim(ctx, first.ID)
	if err != nil || !saved.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("historical timestamp lost: %v %v", saved.CreatedAt, err)
	}
}
