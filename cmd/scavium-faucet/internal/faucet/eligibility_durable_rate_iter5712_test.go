package faucet

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The read-only address eligibility view must agree with the durable per-
// address attempt limit. Repeated reads must not spend any quota themselves.
func TestIter5712PersistentEligibilityReflectsDurableAddressRateLimit(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.RateLimitAddrPerDay = 1
	cfg.RateLimitIPPerHour = 0
	now := persistentTestNow()
	svc := newPersistentTestService(t, store, cfg, now)
	ctx := context.Background()
	addr := persistentTestAddress()
	initial, err := svc.AddressStatus(ctx, addr)
	if err != nil || !initial.Eligible {
		t.Fatalf("initial: %v %+v", err, initial)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, IdempotencyKey: "rate5712-first"}); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	for i := 0; i < 3; i++ {
		status, err := svc.AddressStatus(ctx, addr)
		if err != nil || status.Eligible || status.Reason != "rate_limited" || status.NextEligibleTime == "" || len(status.Tokens) != 1 || status.Tokens[0].Reason != "rate_limited" {
			t.Fatalf("read %d: %v %+v", i, err, status)
		}
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, IdempotencyKey: "rate5712-second"}); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("second claim bypassed durable limit: %v", err)
	}
	if _, err := store.GetClaimByIdempotencyKey(ctx, "rate5712-second"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("denial persisted claim/key: %v", err)
	}
}
