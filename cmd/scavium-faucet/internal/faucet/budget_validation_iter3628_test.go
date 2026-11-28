package faucet

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

func TestBudget3628InvalidScopeRejectedWithoutStore(t *testing.T) {
	svc := &PersistentReadService{now: time.Now}
	_, err := svc.dailyBudgetStatus(context.Background(), "  \t ")
	if err == nil || !strings.Contains(err.Error(), "token id required") {
		t.Fatalf("expected invalid scope, got %v", err)
	}
}

func TestBudget3629NegativeConfiguredCapFailsClosed(t *testing.T) {
	svc := &PersistentReadService{claims: &globalOnlyBudget3618{}, cfg: config.Config{DailyBudgetWei: big.NewInt(-10)}, now: time.Now}
	_, err := svc.dailyBudgetStatus(context.Background(), "native")
	if err == nil || !strings.Contains(err.Error(), "cannot be negative") {
		t.Fatalf("expected negative cap error, got %v", err)
	}
}
