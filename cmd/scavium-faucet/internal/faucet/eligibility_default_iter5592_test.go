package faucet

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func twoTokenEligibilityConfig5592() config.Config {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600
	cfg.DailyBudgetWei = big.NewInt(1000)
	cfg.DefaultTokenID = "native"
	cfg.Tokens = []config.TokenConfig{
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(100)},
		{ID: "other", Symbol: "OTHER", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(5), DailyBudgetWei: big.NewInt(4)},
	}
	return cfg
}

// A bare POST /claim resolves to the configured default token. A different
// token's exhausted budget must not make the legacy/default summary negative.
func TestIter5592InMemorySummaryTracksDefaultTokenNotAllTokens(t *testing.T) {
	cfg := twoTokenEligibilityConfig5592()
	svc := NewInMemoryReadService(cfg)
	status, err := svc.AddressStatus(context.Background(), persistentTestAddress())
	if err != nil {
		t.Fatal(err)
	}
	if !status.Eligible || status.Reason != "eligible" || len(status.Tokens) != 2 || !status.Tokens[0].Eligible || status.Tokens[1].Eligible || status.Tokens[1].Reason != "daily_budget_exceeded" {
		t.Fatalf("default claim is fundable, other is not: %+v", status)
	}
}

func TestIter5593SQLiteSummaryTracksDefaultTokenAndWriter(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := twoTokenEligibilityConfig5592()
	svc := newPersistentTestService(t, store, cfg, persistentTestNow())
	status, err := svc.AddressStatus(context.Background(), persistentTestAddress())
	if err != nil {
		t.Fatal(err)
	}
	if !status.Eligible || status.Reason != "eligible" || len(status.Tokens) != 2 || !status.Tokens[0].Eligible || status.Tokens[1].Eligible {
		t.Fatalf("summary disagrees with default-token writer: %+v", status)
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()}); err != nil {
		t.Fatalf("default claim should commit: %v", err)
	}
}

func TestIter5594SQLiteOtherTokenCooldownDoesNotBlockDefaultSummary(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := twoTokenEligibilityConfig5592()
	cfg.Tokens[1].DailyBudgetWei = big.NewInt(100)
	now := persistentTestNow().Add(-time.Minute)
	svc := newPersistentTestService(t, store, cfg, now)
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), TokenID: "other"}); err != nil {
		t.Fatalf("seed other token: %v", err)
	}
	later := newPersistentTestService(t, store, cfg, now.Add(time.Minute))
	later.SetClaimIDGenerator(func() (string, error) { return "claim_iter5594_second", nil })
	status, err := later.AddressStatus(context.Background(), persistentTestAddress())
	if err != nil {
		t.Fatal(err)
	}
	if !status.Eligible || status.Reason != "eligible" || status.CooldownRemainingSeconds != 0 || status.NextEligibleTime != "" || len(status.Tokens) != 2 || !status.Tokens[0].Eligible || status.Tokens[1].Eligible || status.Tokens[1].CooldownRemainingSeconds < 500 {
		t.Fatalf("other token must not cool down default summary: %+v", status)
	}
	if _, err := later.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()}); err != nil {
		t.Fatalf("default writer accepts independent cooldown: %v", err)
	}
}

// A global configured cap is informational in a token-scoped writer path:
// the default token's own effective cap is enforced transactionally.
func TestIter5595SQLiteGlobalBudgetSummaryDoesNotOverrideTokenBudget(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := twoTokenEligibilityConfig5592()
	cfg.DailyBudgetWei = big.NewInt(41)
	cfg.Tokens[1].DailyBudgetWei = big.NewInt(100)
	svc := newPersistentTestService(t, store, cfg, persistentTestNow())
	status, err := svc.AddressStatus(context.Background(), persistentTestAddress())
	if err != nil {
		t.Fatal(err)
	}
	if status.DailyBudget == nil || status.DailyBudget.RemainingWei != "41" || !status.Eligible || !status.Tokens[0].Eligible {
		t.Fatalf("global informational cap overrode token writer cap: %+v globalbudget=%+v", status, status.DailyBudget)
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()}); err != nil {
		t.Fatalf("default token writer must match eligibility: %v", err)
	}
}
