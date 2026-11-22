package faucet

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1909–1911: cancellation must win even when no backing store is configured.
// These fast paths previously could acknowledge a canceled budget read.
func TestParity1910NilStoreBudgetCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := &PersistentReadService{}
	_, err := svc.dailyBudgetStatus(ctx, "native")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled budget status, got %v", err)
	}
}

func TestParity1909TokenStatusCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := &PersistentReadService{}
	_, err := svc.tokenStatuses(ctx, common.Address{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled token statuses, got %v", err)
	}
}
