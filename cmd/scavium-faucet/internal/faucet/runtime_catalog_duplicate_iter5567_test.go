package faucet

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type duplicateSnapshotCatalog5567 struct {
	domain.ClaimStore
	entries []domain.FaucetTokenCatalogEntry
}

func (s *duplicateSnapshotCatalog5567) ListEnabledFaucetTokens(context.Context) ([]domain.FaucetTokenCatalogEntry, error) {
	return s.entries, nil
}
func (s *duplicateSnapshotCatalog5567) ListFaucetTokens(context.Context, bool, int, int) ([]domain.FaucetTokenCatalogEntry, error) {
	panic("snapshot interface must be preferred")
}
func (s *duplicateSnapshotCatalog5567) GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, domain.ErrNotFound
}

func TestIter5567CatalogSnapshotDuplicateIdentityFailsClosed(t *testing.T) {
	store := &duplicateSnapshotCatalog5567{entries: []domain.FaucetTokenCatalogEntry{
		{ID: "asset-a", Symbol: "A", Enabled: true, AmountWei: big.NewInt(1)},
		{ID: "asset-a", Symbol: "B", Enabled: true, AmountWei: big.NewInt(2)},
	}}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	if _, err := svc.runtimeTokens(context.Background()); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("snapshot identity conflict must fail closed, got %v", err)
	}
	if _, err := svc.Tokens(context.Background()); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("public wallet catalog must not publish conflicting asset identity, got %v", err)
	}
}

func TestIter5567CatalogPagedDuplicateIdentityFailsClosed(t *testing.T) {
	store := &paginatedCatalogClaims{failOffset: -1, tokens: []domain.FaucetTokenCatalogEntry{
		{ID: "asset-a", Symbol: "A", Enabled: true, AmountWei: big.NewInt(1)},
		{ID: "asset-a", Symbol: "B", Enabled: true, AmountWei: big.NewInt(2)},
	}}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	if _, err := svc.runtimeTokens(context.Background()); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("legacy paginated adapter must reject conflicting token identities, got %v", err)
	}
}
