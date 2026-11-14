package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestDynamicBudgetUsesCurrentCatalogValueInsideClaimTransaction(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: "dynamic-budget-race", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(10), DailyBudgetWei: big.NewInt(100), Enabled: true, Source: "admin"}
	if _, err := store.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	// The preflight saw 100, but an administrator lowered the budget to 5.
	token.DailyBudgetWei = big.NewInt(5)
	if _, err := store.UpdateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("dynamic-budget-race-claim")
	claim.TokenID = token.ID
	claim.AmountWei = big.NewInt(10)
	now := time.Now().UTC()
	created, _, reason, err := store.CreateClaimWithCatalogBudget(ctx, claim, "", token.ID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
	if err != nil {
		t.Fatal(err)
	}
	if reason != "daily_budget_exceeded" || created.ID != "" {
		t.Fatalf("created=%+v reason=%q", created, reason)
	}
	if _, err := store.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("claim persisted despite budget: %v", err)
	}
	// Static configuration takes precedence even when the catalog has a colliding ID.
	claim.ID = "static-budget-priority"
	created, _, reason, err = store.CreateClaimWithCatalogBudget(ctx, claim, "", token.ID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true)
	if err != nil || reason != "" || created.ID != claim.ID {
		t.Fatalf("static precedence: created=%+v reason=%q err=%v", created, reason, err)
	}
}

func TestDynamicBudgetRejectsDisabledTokenInsideClaimTransaction(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: "disabled-budget-race", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(10), Enabled: true, Source: "admin"}
	if _, err := store.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	token.Enabled = false
	if _, err := store.UpdateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("disabled-budget-race-claim")
	claim.TokenID = token.ID
	now := time.Now().UTC()
	if _, _, _, err := store.CreateClaimWithCatalogBudget(ctx, claim, "", token.ID, now.Add(-time.Hour), now.Add(time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false); err == nil {
		t.Fatal("disabled dynamic token accepted")
	}
	if _, err := store.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("claim persisted: %v", err)
	}
}
