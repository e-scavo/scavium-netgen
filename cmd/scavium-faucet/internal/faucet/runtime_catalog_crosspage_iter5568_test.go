package faucet

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5568CatalogCrossPageDuplicateFailsClosed(t *testing.T) {
	store := &paginatedCatalogClaims{failOffset: -1}
	for i := 0; i < 500; i++ {
		store.tokens = append(store.tokens, domain.FaucetTokenCatalogEntry{ID: fmt.Sprintf("dynamic-%03d", i), Enabled: true, AmountWei: big.NewInt(1)})
	}
	store.tokens = append(store.tokens, domain.FaucetTokenCatalogEntry{ID: "dynamic-000", Enabled: true, AmountWei: big.NewInt(2)})
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	if _, err := svc.runtimeTokens(context.Background()); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("cross-page duplicated asset must fail closed, got %v", err)
	}
	if len(store.calls) != 2 {
		t.Fatalf("expected both pages to be evaluated, calls=%v", store.calls)
	}
}

func TestIter5568CatalogEmptyDynamicIdentityFailsClosed(t *testing.T) {
	tests := []struct {
		name  string
		store domain.ClaimStore
	}{
		{"snapshot", &duplicateSnapshotCatalog5567{entries: []domain.FaucetTokenCatalogEntry{{ID: "", Symbol: "BAD", Enabled: true, AmountWei: big.NewInt(1)}}}},
		{"paged", &paginatedCatalogClaims{failOffset: -1, tokens: []domain.FaucetTokenCatalogEntry{{ID: "", Symbol: "BAD", Enabled: true, AmountWei: big.NewInt(1)}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, tt.store, nil, nil)
			if _, err := svc.runtimeTokens(context.Background()); err == nil || !strings.Contains(err.Error(), "empty") {
				t.Fatalf("empty dynamic identity cannot appear in public catalog, got %v", err)
			}
		})
	}
}

func TestIter5570StaticConfiguredIdentityKeepsPriority(t *testing.T) {
	store := &duplicateSnapshotCatalog5567{entries: []domain.FaucetTokenCatalogEntry{
		{ID: "native", Symbol: "OTHER", Enabled: true, AmountWei: big.NewInt(999)},
		{ID: "other-token", Symbol: "OTHER", Enabled: true, AmountWei: big.NewInt(2)},
	}}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	tokens, err := svc.runtimeTokens(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 2 || tokens[0].ID != "native" || tokens[0].Symbol != "SCAV" || tokens[0].AmountWei.String() != "1" || tokens[1].ID != "other-token" {
		t.Fatalf("dynamic catalog changed configured-token precedence: %+v", tokens)
	}
}
