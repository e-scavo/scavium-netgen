package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3472: an already committed approval must be replayable after the
// original accounting interval has elapsed. The retry is not a new approval
// and must not re-evaluate the current window or consume the budget twice.
func TestApproval3472IdempotentReplayAfterAccountingWindow(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("replay-window-3472")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(2)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	key := "approval-replay-window-3472"
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	created, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, key, claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("first create: %q %v", reason, err)
	}
	// An old but structurally valid accounting window must not invalidate an
	// idempotent retry; for a different key it must still reject a new claim.
	oldStart, oldEnd := now.Add(-3*time.Hour), now.Add(-2*time.Hour)
	replay, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, key, claim.TokenID, oldStart, oldEnd, big.NewInt(100), "", nil, statuses)
	if err != nil || reason != "" || replay.ID != created.ID {
		t.Fatalf("replay: id=%q reason=%q err=%v", replay.ID, reason, err)
	}
	// A replay may also omit the now-irrelevant historical window entirely.
	replay, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, key, claim.TokenID, time.Time{}, time.Time{}, big.NewInt(100), "", nil, statuses)
	if err != nil || reason != "" || replay.ID != created.ID {
		t.Fatalf("replay without window: id=%q reason=%q err=%v", replay.ID, reason, err)
	}
	different := claim
	different.ID = "new-window-3472"
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, different, "new-key-3472", different.TokenID, oldStart, oldEnd, big.NewInt(100), "", nil, statuses)
	if err != nil || reason != "invalid_budget_window" {
		t.Fatalf("new claim: reason=%q err=%v", reason, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id IN (?, ?)", claim.ID, different.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one persisted request, got %d", count)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID); err != nil {
		t.Fatal(err)
	}
}
