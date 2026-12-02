package admin

import (
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestIter5640AdminRejectsCooldownDurationOverflow(t *testing.T) {
	if _, err := runtimePolicyFromRequest(SetRuntimePolicyRequest{CooldownSeconds: domain.MaxCooldownSeconds + 1}); !errors.Is(err, ErrInvalidRuntimePolicy) {
		t.Fatalf("admin accepted unsafe policy: %v", err)
	}
	if _, err := runtimePolicyFromRequest(SetRuntimePolicyRequest{CooldownSeconds: domain.MaxCooldownSeconds}); err != nil {
		t.Fatalf("admin rejected representable boundary: %v", err)
	}
}
