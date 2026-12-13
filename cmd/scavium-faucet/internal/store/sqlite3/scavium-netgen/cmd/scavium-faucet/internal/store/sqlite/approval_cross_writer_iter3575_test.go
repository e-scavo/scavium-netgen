package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3575: both production budget writers must share one accounting clock.
// A historical CreatedAt must not bypass the cap when the next approval uses
// the other writer, including after closing and reopening the SQLite database.
func TestClaim3575CrossWriterApprovalBudgetSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "cross-writer.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	first := testClaim("cross-3575-legacy")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(7)
	first.CreatedAt = now.Add(-72 * time.Hour)
	first.UpdatedAt = now
	_, _, exceeded, err := s.createClaimWithBudget(ctx, first, "cross-3575-legacy", "native", start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("legacy approval: exceeded=%v err=%v", exceeded, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("usage after restart: %v %v", used, err)
	}
	second := testClaim("cross-3575-policy")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(4)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, second, "cross-3575-policy", "native", start, end, big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "daily_budget_exceeded" {
		t.Fatalf("cross writer must reject: %q %v", reason, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", second.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected claim persisted: %d %v", count, err)
	}
}

// Iter3576: reverse the writer order, check replay and independent token scope.
func TestClaim3576ReverseCrossWriterIdempotencyAndTokenIsolation(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "reverse.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	first := testClaim("cross-3576-policy")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(8)
	first.CreatedAt = now.Add(-72 * time.Hour)
	first.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, first, "cross-3576-policy", "native", start, end, big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("policy approval: %q %v", reason, err)
	}
	second := testClaim("cross-3576-legacy")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(3)
	_, _, exceeded, err := s.createClaimWithBudget(ctx, second, "cross-3576-legacy", "native", start, end, big.NewInt(10), statuses)
	if err != nil || !exceeded {
		t.Fatalf("legacy must reject: %v %v", exceeded, err)
	}
	other := testClaim("cross-3576-other")
	other.TokenID = "other"
	other.AmountWei = big.NewInt(3)
	_, _, exceeded, err = s.createClaimWithBudget(ctx, other, "cross-3576-other", "other", start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("other token must pass: %v %v", exceeded, err)
	}
	_, _, reason, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, first, "cross-3576-policy", "native", start, end, big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("idempotent replay: %q %v", reason, err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(8)) != 0 {
		t.Fatalf("replay duplicated usage: %v %v", used, err)
	}
}
