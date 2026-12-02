package faucet

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestIter5641InMemoryInvalidCooldownCannotAdvertiseOrApproveClaims(t *testing.T) {
	cfg := testConfig()
	cfg.CooldownSeconds = domain.MaxCooldownSeconds + 1
	svc := NewInMemoryReadService(cfg)
	if _, err := svc.AddressStatus(context.Background(), persistentTestAddress()); err == nil {
		t.Fatal("in-memory eligibility accepted unsafe configuration")
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()}); err == nil {
		t.Fatal("in-memory writer admitted claim with unsafe cooldown")
	}
}
