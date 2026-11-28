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

type negativeBudget3621 struct {
	domain.ClaimStore
	token string
}

func (s *negativeBudget3621) DailyClaimAmountWeiForToken(_ context.Context, token string, _, _ time.Time, _ []domain.ClaimStatus) (*big.Int, error) {
	s.token = token
	return big.NewInt(-1), nil
}
func TestBudget3621NegativeUsageFailsClosed(t *testing.T) {
	store := &negativeBudget3621{}
	svc := &PersistentReadService{claims: store, cfg: config.Config{DailyBudgetWei: big.NewInt(10)}, now: time.Now}
	_, err := svc.dailyBudgetStatus(context.Background(), " native ")
	if err == nil || !strings.Contains(err.Error(), "negative usage") {
		t.Fatalf("expected negative usage rejection, got %v", err)
	}
	if store.token != "native" {
		t.Fatalf("token scope not normalized: %q", store.token)
	}
}
func TestBudget3622MissingGlobalAdapterFailsClosed(t *testing.T) {
	svc := &PersistentReadService{claims: &struct{ domain.ClaimStore }{}, cfg: config.Config{DailyBudgetWei: big.NewInt(10)}, now: time.Now}
	_, err := svc.dailyBudgetStatus(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "global daily budget accounting unavailable") {
		t.Fatalf("expected missing global adapter rejection, got %v", err)
	}
}

func TestBudget3623WhitespaceTokenDoesNotBecomeGlobal(t *testing.T) {
	svc := &PersistentReadService{claims: &globalOnlyBudget3618{}, cfg: config.Config{DailyBudgetWei: big.NewInt(10)}, now: time.Now}
	_, err := svc.dailyBudgetStatus(context.Background(), "   ")
	if err == nil || !strings.Contains(err.Error(), "token id required") {
		t.Fatalf("expected scope rejection, got %v", err)
	}
}
