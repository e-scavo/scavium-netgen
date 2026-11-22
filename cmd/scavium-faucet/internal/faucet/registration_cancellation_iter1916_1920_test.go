package faucet

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"testing"
	"time"
)

func TestIter1916InMemoryRegistrationPreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := NewInMemoryReadService(config.Config{})
	_, err := svc.SubmitTokenRegistration(ctx, registrationCancelRequest())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled before validation, got %v", err)
	}
}
func TestIter1917InMemoryRegistrationClockCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewInMemoryReadServiceWithClock(config.Config{}, func() time.Time { cancel(); return time.Now() })
	_, err := svc.SubmitTokenRegistration(ctx, registrationCancelRequest())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled after clock, got %v", err)
	}
}
