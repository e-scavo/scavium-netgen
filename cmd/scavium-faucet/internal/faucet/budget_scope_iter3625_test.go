package faucet

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Invalid scope must not be hidden by an unset budget (the previous early return).
func TestBudget3625WhitespaceScopeRejectedWithoutBudget(t *testing.T) {
	svc := &PersistentReadService{claims: &struct{ domain.ClaimStore }{}, cfg: config.Config{}, now: time.Now}
	_, err := svc.dailyBudgetStatus(context.Background(), "  \t ")
	if err == nil || !strings.Contains(err.Error(), "token id required") {
		t.Fatalf("expected invalid token scope, got %v", err)
	}
}

func TestBudget3626DirectPolicyLookupRejectsWhitespaceScope(t *testing.T) {
	svc := &PersistentReadService{cfg: config.Config{}, now: time.Now}
	_, err := svc.dailyBudgetForTokenID(context.Background(), " \t ")
	if err == nil || !strings.Contains(err.Error(), "token id required") {
		t.Fatalf("expected invalid token scope, got %v", err)
	}
}
