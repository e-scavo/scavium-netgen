package faucet

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Public eligibility must use the committed approval timestamp, not a
// caller-supplied historical CreatedAt. The historical claim remains intact.
func TestIter5632SQLitePublicCooldownUsesApprovalInstant(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	claim := domain.Claim{
		ID: "historical-5632", Address: persistentTestAddress(), TokenID: "native",
		TokenSymbol: "SCAV", TokenType: domain.TokenTypeNative, TokenDecimals: 18,
		AmountWei: big.NewInt(42), Status: domain.ClaimStatusQueued,
		CreatedAt: now.Add(-24 * time.Hour), UpdatedAt: now.Add(-24 * time.Hour),
	}
	if created, _, reason, err := store.CreateClaimWithCatalogBudgetAndCooldown(ctx, claim, "history-5632", "native", dayStart, dayStart.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, 600); err != nil || reason != "" || created.ID == "" {
		t.Fatalf("first approval: %+v reason=%q err=%v", created, reason, err)
	}
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600
	cfg.DailyBudgetWei = nil
	svc := newPersistentTestService(t, store, cfg, time.Now().UTC())
	svc.rateLimiter = nil
	status, err := svc.AddressStatus(ctx, claim.Address)
	if err != nil {
		t.Fatal(err)
	}
	if status.Eligible || status.CooldownRemainingSeconds < 595 {
		t.Fatalf("eligibility ignored approval time: %+v", status)
	}
	original, err := store.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !original.CreatedAt.Equal(claim.CreatedAt) {
		t.Fatalf("historical CreatedAt altered: got %s want %s", original.CreatedAt, claim.CreatedAt)
	}
}
