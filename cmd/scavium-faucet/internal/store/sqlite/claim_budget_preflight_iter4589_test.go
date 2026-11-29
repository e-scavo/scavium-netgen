package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"
)

func TestClaim4589BudgetWritersRejectNonCanonicalClaimID(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("claim-4589")
	c.TokenID = "token-4589"
	c.ID = " " + c.ID + " "
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	end := start.Add(24 * time.Hour)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "key-4589", c.TokenID, start, end, big.NewInt(1000000000), "", nil, nil)
	if err != nil || reason != "invalid_claim" {
		t.Fatalf("budget accepted alias: %q %v", reason, err)
	}
	_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudget(ctx, c, "key-4589", start, end, big.NewInt(1000000000), nil)
	if err == nil {
		t.Fatal("daily budget accepted alias")
	}
	_, _, _, err = s.CreateClaimWithDailyCatalogBudget(ctx, c, "key-4589", " "+c.TokenID, start, end, big.NewInt(1000000000), nil, true)
	if err == nil {
		t.Fatal("catalog budget accepted alias")
	}
	var nilStore *Store
	_, _, _, err = nilStore.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, nil, "", nil, nil)
	if err == nil {
		t.Fatal("nil store accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudget(canceled, c, "", start, end, nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}
