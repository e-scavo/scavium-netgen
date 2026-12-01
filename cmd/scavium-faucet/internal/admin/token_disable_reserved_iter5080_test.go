package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A runtime configuration refresh may reserve an ID which already existed
// dynamically. Both administrative implementations must reject revocation
// without changing that token or writing a success audit.
func TestTokenDisable5080ReservedPolicyFallback(t *testing.T) {
	ctx := context.Background()
	for _, hybrid := range []bool{false, true} {
		var svc *InMemoryAdminService
		if hybrid {
			svc = NewSQLiteReadAdminService(nil).fallback
		} else {
			svc = NewInMemoryAdminService()
		}
		svc.mu.Lock()
		// Direct fixture models a legacy row predating a configuration refresh.
		svc.dynamicTokens["legacy-reserved"] = tokenDisableReservedFixture5080()
		svc.mu.Unlock()
		svc.SetReservedTokenIDs([]string{"legacy-reserved"})
		if err := svc.DisableToken(ctx, "legacy-reserved", "operator"); !errors.Is(err, ErrInvalidTokenDisableInput) {
			t.Fatalf("hybrid=%v: got %v", hybrid, err)
		}
		svc.mu.Lock()
		enabled := svc.dynamicTokens["legacy-reserved"].Enabled
		svc.mu.Unlock()
		if !enabled {
			t.Fatalf("hybrid=%v: reserved token was disabled", hybrid)
		}
	}
	adapter := NewSQLiteReadAdminService(nil)
	adapter.fallback.mu.Lock()
	adapter.fallback.dynamicTokens["legacy-reserved"] = tokenDisableReservedFixture5080()
	adapter.fallback.mu.Unlock()
	adapter.SetReservedTokenIDs([]string{"legacy-reserved"})
	if err := adapter.DisableToken(ctx, "legacy-reserved", "operator"); !errors.Is(err, ErrInvalidTokenDisableInput) {
		t.Fatalf("adapter fallback reserved: %v", err)
	}
	adapter.fallback.mu.Lock()
	stillEnabled := adapter.fallback.dynamicTokens["legacy-reserved"].Enabled
	adapter.fallback.mu.Unlock()
	if !stillEnabled {
		t.Fatal("adapter disabled a configuration-reserved token")
	}
}

func tokenDisableReservedFixture5080() domain.FaucetTokenCatalogEntry {
	return domain.FaucetTokenCatalogEntry{ID: "legacy-reserved", Enabled: true, OwnerAddress: common.Address{}}
}
