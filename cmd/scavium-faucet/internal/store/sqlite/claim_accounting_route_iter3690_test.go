package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// The unbudgeted compatibility route must not allow a historical CreatedAt to
// escape a subsequent budget decision made by a different writer.
func TestClaim3690DirectWriterThenBudgetedWriterUsesAccountingDay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Now().UTC().Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	old := start.Add(-96 * time.Hour)
	first := testClaim("route-3690-direct")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(6)
	first.Status = domain.ClaimStatusQueued
	first.CreatedAt = old
	first.UpdatedAt = old
	if _, err := s.CreateClaimWithIdempotency(ctx, first, "route-3690-direct-key"); err != nil {
		t.Fatal(err)
	}
	second := testClaim("route-3690-budget")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(5)
	second.Status = domain.ClaimStatusQueued
	second.CreatedAt = old
	second.UpdatedAt = old
	_, used, rejected, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, second, "route-3690-budget-key", "native", start, end, big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || !rejected || used == nil || used.Cmp(big.NewInt(6)) != 0 {
		t.Fatalf("used=%v rejected=%v err=%v", used, rejected, err)
	}
	if _, err := s.GetClaim(ctx, second.ID); err == nil {
		t.Fatal("over-budget claim persisted")
	}
}

// Idempotent replay must not relocate an already accounted claim into another day.
func TestClaim3691DirectReplayCannotMoveAccountingDay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Now().UTC().Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	first := testClaim("route-3691-original")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(3)
	first.Status = domain.ClaimStatusQueued
	first.CreatedAt = start.Add(-48 * time.Hour)
	first.UpdatedAt = first.CreatedAt
	if _, err := s.CreateClaimWithIdempotency(ctx, first, "route-3691-key"); err != nil {
		t.Fatal(err)
	}
	var before string
	if err := s.db.QueryRowContext(ctx, "SELECT accounting_at_3675 FROM requests WHERE id=?", first.ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	replay := first
	replay.ID = "route-3691-replay"
	replay.CreatedAt = start.Add(48 * time.Hour)
	replay.UpdatedAt = replay.CreatedAt
	if _, err := s.CreateClaimWithIdempotency(ctx, replay, "route-3691-key"); err != nil {
		t.Fatal(err)
	}
	var after string
	if err := s.db.QueryRowContext(ctx, "SELECT accounting_at_3675 FROM requests WHERE id=?", first.ID).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatalf("replay moved accounting date: %q -> %q", before, after)
	}
	current, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || current.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("usage=%v err=%v", current, err)
	}
}
