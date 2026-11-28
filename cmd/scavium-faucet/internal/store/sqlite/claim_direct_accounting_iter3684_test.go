package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3684DirectWriterAccountsAtInsertionNotHistoricalCreation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	old := start.Add(-48 * time.Hour)
	claim := testClaim("direct-accounting-3684")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(4)
	claim.Status = domain.ClaimStatusQueued
	claim.CreatedAt = old
	claim.UpdatedAt = old
	saved, err := s.CreateClaimWithIdempotency(ctx, claim, "direct-accounting-key-3684")
	if err != nil {
		t.Fatal(err)
	}
	if !saved.CreatedAt.Equal(old) {
		t.Fatalf("creation timestamp changed: %v", saved.CreatedAt)
	}
	var accounting string
	if err := s.db.QueryRowContext(ctx, "SELECT accounting_at_3675 FROM requests WHERE id=?", claim.ID).Scan(&accounting); err != nil {
		t.Fatal(err)
	}
	at, err := parseTime(accounting)
	if err != nil || at.Before(start) || !at.Before(end) {
		t.Fatalf("accounting timestamp %q: %v", accounting, err)
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	current, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || current.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("current usage %v: %v", current, err)
	}
	historical, err := s.DailyClaimAmountWeiForToken(ctx, "native", old, old.Add(24*time.Hour), statuses)
	if err != nil || historical.Sign() != 0 {
		t.Fatalf("historical usage %v: %v", historical, err)
	}
	replay := claim
	replay.ID = "direct-accounting-3684-retry"
	if _, err := s.CreateClaimWithIdempotency(ctx, replay, "direct-accounting-key-3684"); err != nil {
		t.Fatal(err)
	}
	var after string
	if err := s.db.QueryRowContext(ctx, "SELECT accounting_at_3675 FROM requests WHERE id=?", claim.ID).Scan(&after); err != nil || after != accounting {
		t.Fatalf("idempotent replay altered accounting timestamp %q -> %q: %v", accounting, after, err)
	}
}

func TestClaim3685DirectAndBudgetWritersShareApprovalDayUsage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	old := start.Add(-72 * time.Hour)
	direct := testClaim("direct-accounting-3685")
	direct.TokenID = "native"
	direct.AmountWei = big.NewInt(4)
	direct.Status = domain.ClaimStatusQueued
	direct.CreatedAt = old
	direct.UpdatedAt = old
	if _, err := s.CreateClaimWithIdempotency(ctx, direct, "direct-accounting-3685"); err != nil {
		t.Fatal(err)
	}
	budgeted := testClaim("budget-accounting-3685")
	budgeted.TokenID = "native"
	budgeted.AmountWei = big.NewInt(3)
	budgeted.Status = domain.ClaimStatusQueued
	budgeted.CreatedAt = old
	budgeted.UpdatedAt = old
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	_, used, allowed, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, budgeted, "budget-accounting-3685", "native", start, end, big.NewInt(6), statuses)
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("budget writer did not reject cap exceedance")
	}
	if used == nil || used.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("unexpected usage %v", used)
	}
	if _, err := s.GetClaim(ctx, budgeted.ID); err == nil {
		t.Fatal("rejected claim persisted")
	}
}
