package config

import (
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

func TestIter5640ConfigRejectsCooldownDurationOverflow(t *testing.T) {
	cfg := Defaults()
	cfg.CooldownSeconds = domain.MaxCooldownSeconds + 1
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "cooldown") {
		t.Fatalf("oversized cooldown accepted: %v", err)
	}
	cfg.CooldownSeconds = 0
	if err := cfg.Validate(); err != nil {
		t.Fatalf("safe cooldown rejected: %v", err)
	}
}
