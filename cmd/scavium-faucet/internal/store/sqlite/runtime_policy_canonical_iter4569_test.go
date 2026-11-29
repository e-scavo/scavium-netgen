package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestRuntimePolicy4569RejectsNonCanonicalTokenBudgetWithoutReplacing(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	baseline := domain.RuntimePolicy{CooldownSeconds: 42, TokenDailyBudgetWei: map[string]*big.Int{"native": big.NewInt(90)}}
	if err := s.SetRuntimePolicy(ctx, baseline); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{" native", "native ", " native ", " "} {
		invalid := domain.RuntimePolicy{CooldownSeconds: 11, TokenDailyBudgetWei: map[string]*big.Int{key: big.NewInt(2)}}
		if err := s.SetRuntimePolicy(ctx, invalid); err == nil {
			t.Fatalf("accepted token budget alias %q", key)
		}
		got, err := s.GetRuntimePolicy(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got.CooldownSeconds != 42 || len(got.TokenDailyBudgetWei) != 1 || got.TokenDailyBudgetWei["native"] == nil || got.TokenDailyBudgetWei["native"].Cmp(big.NewInt(90)) != 0 {
			t.Fatalf("invalid policy mutated baseline: %#v", got)
		}
	}
}

func TestRuntimePolicy4571IgnoresPersistedNonCanonicalTokenBudget(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.SetRuntimePolicy(ctx, domain.RuntimePolicy{TokenDailyBudgetWei: map[string]*big.Int{"native": big.NewInt(90)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO runtime_policy (key, value, updated_at) VALUES (?, ?, ?)`, runtimePolicyTokenBudgetPrefix+" native ", "200", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRuntimePolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.TokenDailyBudgetWei) != 1 || got.TokenDailyBudgetWei["native"] == nil || got.TokenDailyBudgetWei["native"].Cmp(big.NewInt(90)) != 0 {
		t.Fatalf("noncanonical persisted alias affected budget: %#v", got.TokenDailyBudgetWei)
	}
}
