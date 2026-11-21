package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// Iter1511: no catalog adapter is not an exemption from context cancellation.
func TestIter1511RuntimeTokensCanceledWithoutCatalog(t *testing.T) {
	svc := NewPersistentReadService(config.Config{}, nil, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.runtimeTokens(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled context, got %v", err)
	}
}

// Iter1512: preserve deadline identity and the normal static-catalog fallback.
func TestIter1512RuntimeTokensDeadlineAndFallback(t *testing.T) {
	svc := NewPersistentReadService(config.Config{}, nil, nil, nil)
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := svc.runtimeTokens(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
	got, err := svc.runtimeTokens(context.Background())
	if err != nil {
		t.Fatalf("static catalog fallback: %v", err)
	}
	if got == nil {
		t.Fatal("static catalog fallback returned nil slice")
	}
}
