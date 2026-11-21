package faucet

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type stuckCatalogClaims struct {
	domain.ClaimStore
	calls int
}

func (s *stuckCatalogClaims) ListFaucetTokens(_ context.Context, _ bool, limit, _ int) ([]domain.FaucetTokenCatalogEntry, error) {
	s.calls++
	result := make([]domain.FaucetTokenCatalogEntry, limit)
	for i := range result {
		result[i] = domain.FaucetTokenCatalogEntry{ID: "duplicate", Enabled: true, AmountWei: big.NewInt(1)}
	}
	return result, nil
}
func (s *stuckCatalogClaims) GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, domain.ErrNotFound
}
func TestIter1496CatalogRepeatedFullPagesFailClosed(t *testing.T) {
	store := &stuckCatalogClaims{}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	_, err := svc.runtimeTokens(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no progress") {
		t.Fatalf("expected pagination progress failure, got %v", err)
	}
	if store.calls != 2 {
		t.Fatalf("unexpected page requests: %d", store.calls)
	}
}
func TestIter1497CatalogCancelledContextFailsBeforeQuery(t *testing.T) {
	store := &stuckCatalogClaims{}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.runtimeTokens(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if store.calls != 0 {
		t.Fatalf("queried cancelled context %d times", store.calls)
	}
}

type cancelAfterPageCatalog struct {
	domain.ClaimStore
	cancel context.CancelFunc
	calls  int
}

func (s *cancelAfterPageCatalog) ListFaucetTokens(_ context.Context, _ bool, limit, _ int) ([]domain.FaucetTokenCatalogEntry, error) {
	s.calls++
	if s.calls > 1 {
		return nil, errors.New("second page must not be queried")
	}
	page := make([]domain.FaucetTokenCatalogEntry, limit)
	for i := range page {
		page[i] = domain.FaucetTokenCatalogEntry{ID: fmt.Sprintf("token-%03d", i), Enabled: true, AmountWei: big.NewInt(1)}
	}
	s.cancel()
	return page, nil
}
func (s *cancelAfterPageCatalog) GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, domain.ErrNotFound
}
func TestIter1498CatalogCancellationBetweenPages(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := &cancelAfterPageCatalog{cancel: cancel}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	_, err := svc.runtimeTokens(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if store.calls != 1 {
		t.Fatalf("expected one page, got %d", store.calls)
	}
}
