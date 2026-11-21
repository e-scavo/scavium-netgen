package faucet

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"
)

// Iter1538-1541: a canceled request must not be interpreted as an
// authorization success when an optional adapter is absent or a limit is off.
func TestIter1538CanceledBlocklistWithoutAdapter(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &PersistentReadService{}
	if err := s.enforceBlocklist(ctx, ClaimRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
func TestIter1539CanceledRateLimitsWithoutAdapter(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &PersistentReadService{}
	if err := s.enforceRateLimits(ctx, ClaimRequest{}, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
func TestIter1540CanceledDisabledRateLimit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &PersistentReadService{}
	if err := s.allowRateLimit(ctx, "", 0, time.Hour, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
func TestIter1541CanceledCampaignWithoutCampaign(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &PersistentReadService{}
	_, _, err := s.enforceCampaign(ctx, ClaimRequest{}, "", big.NewInt(1))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
