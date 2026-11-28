package faucet

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type globalOnlyBudget3618 struct {
	domain.ClaimStore
	calls int
}

func (s *globalOnlyBudget3618) DailyClaimAmountWei(context.Context, time.Time, time.Time, []domain.ClaimStatus) (*big.Int, error) {
	s.calls++
	return big.NewInt(0), nil
}

func TestBudget3618TokenScopedReadDoesNotFallbackToGlobal(t *testing.T) {
	store := &globalOnlyBudget3618{}
	svc := &PersistentReadService{claims: store, cfg: config.Config{DailyBudgetWei: big.NewInt(10)}, now: func() time.Time { return time.Now().UTC() }}
	_, err := svc.dailyBudgetStatus(context.Background(), "native")
	if err == nil || !strings.Contains(err.Error(), "token-scoped budget accounting unavailable") {
		t.Fatalf("expected fail closed, got %v", err)
	}
	if store.calls != 0 {
		t.Fatalf("global accounting called %d times", store.calls)
	}
}

type nilScopedBudget3619 struct{ domain.ClaimStore }

func (*nilScopedBudget3619) DailyClaimAmountWeiForToken(context.Context, string, time.Time, time.Time, []domain.ClaimStatus) (*big.Int, error) {
	return nil, nil
}

func TestBudget3619NilScopedUsageFailsClosed(t *testing.T) {
	svc := &PersistentReadService{claims: &nilScopedBudget3619{}, cfg: config.Config{DailyBudgetWei: big.NewInt(10)}, now: func() time.Time { return time.Now().UTC() }}
	_, err := svc.dailyBudgetStatus(context.Background(), "native")
	if err == nil || !strings.Contains(err.Error(), "returned no usage") {
		t.Fatalf("expected fail closed, got %v", err)
	}
}
