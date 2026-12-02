package faucet

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

func TestIter5600BudgetWriterReasonClassificationHandlesConcurrentPolicyChange(t *testing.T) {
	for _, tc := range []struct {
		name, reason         string
		used, amount, budget *big.Int
		want                 error
		wantReason           string
	}{
		{"new_policy_cap", "daily_budget_exceeded", nil, big.NewInt(42), nil, ErrDailyBudgetExceeded, "daily_budget_exceeded"},
		{"missing_accounting", "daily_budget_exceeded", nil, big.NewInt(42), big.NewInt(41), ErrDailyBudgetExceeded, "daily_budget_exceeded"},
		{"ordinary_cap", "daily_budget_exceeded", big.NewInt(30), big.NewInt(42), big.NewInt(41), ErrDailyBudgetExceeded, "daily budget exceeded:"},
		{"timestamp", "invalid_claim_timestamp", nil, big.NewInt(42), nil, ErrClaimRejected, "invalid_claim_timestamp"},
		{"unknown", "invalid_budget_statuses", nil, big.NewInt(42), nil, nil, "atomic claim writer rejected invalid state"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := budgetWriterRejection5599(tc.reason, tc.used, tc.amount, tc.budget)
			if err == nil {
				t.Fatal("writer rejection unexpectedly succeeded")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("reason=%q wrong type: %v", tc.reason, err)
			}
			if tc.want == nil && (errors.Is(err, ErrDailyBudgetExceeded) || errors.Is(err, ErrClaimRejected)) {
				t.Fatalf("internal error exposed as client claim/budget denial: %v", err)
			}
			if got := err.Error(); !strings.Contains(got, tc.wantReason) {
				t.Fatalf("unexpected reason: %s", got)
			}
		})
	}
}
