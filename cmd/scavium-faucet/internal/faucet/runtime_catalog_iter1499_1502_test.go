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

type oversizedCatalogClaims struct {
	domain.ClaimStore
	calls int
}

func (s *oversizedCatalogClaims) ListFaucetTokens(_ context.Context, _ bool, limit, _ int) ([]domain.FaucetTokenCatalogEntry, error) {
	s.calls++
	entries := make([]domain.FaucetTokenCatalogEntry, limit+1)
	for i := range entries {
		entries[i] = domain.FaucetTokenCatalogEntry{ID: fmt.Sprintf("t-%d", i), Enabled: true, AmountWei: big.NewInt(1)}
	}
	return entries, nil
}
func (s *oversizedCatalogClaims) GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, domain.ErrNotFound
}
func TestIter1499OversizedCatalogPageFailsClosed(t *testing.T) {
	store := &oversizedCatalogClaims{}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	_, err := svc.runtimeTokens(context.Background())
	if err == nil || !strings.Contains(err.Error(), "page size") {
		t.Fatalf("expected oversized page failure: %v", err)
	}
	if store.calls != 1 {
		t.Fatalf("expected one query, got %d", store.calls)
	}
}

type cancelDuringPageClaims struct {
	domain.ClaimStore
	cancel context.CancelFunc
	calls  int
}

func (s *cancelDuringPageClaims) ListFaucetTokens(_ context.Context, _ bool, _ int, _ int) ([]domain.FaucetTokenCatalogEntry, error) {
	s.calls++
	s.cancel()
	return nil, nil
}
func (s *cancelDuringPageClaims) GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, domain.ErrNotFound
}
func TestIter1500CancelDuringShortPage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := &cancelDuringPageClaims{cancel: cancel}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	_, err := svc.runtimeTokens(ctx)
	if !errors.Is(err, context.Canceled) || store.calls != 1 {
		t.Fatalf("cancellation lost: %v, calls %d", err, store.calls)
	}
}

type cancelSnapshotClaims struct {
	domain.ClaimStore
	cancel context.CancelFunc
	calls  int
}

func (s *cancelSnapshotClaims) ListFaucetTokens(context.Context, bool, int, int) ([]domain.FaucetTokenCatalogEntry, error) {
	panic("snapshot must be preferred")
}
func (s *cancelSnapshotClaims) GetFaucetToken(context.Context, string) (domain.FaucetTokenCatalogEntry, error) {
	return domain.FaucetTokenCatalogEntry{}, domain.ErrNotFound
}
func (s *cancelSnapshotClaims) ListEnabledFaucetTokens(_ context.Context) ([]domain.FaucetTokenCatalogEntry, error) {
	s.calls++
	if s.cancel != nil {
		s.cancel()
	}
	return nil, nil
}
func TestIter1501CancelledSnapshotBeforeQuery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	store := &cancelSnapshotClaims{}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	_, err := svc.runtimeTokens(ctx)
	if !errors.Is(err, context.Canceled) || store.calls != 0 {
		t.Fatalf("cancellation lost: %v, calls %d", err, store.calls)
	}
}
func TestIter1502CancelledSnapshotDuringQuery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := &cancelSnapshotClaims{cancel: cancel}
	svc := NewPersistentReadService(config.Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}, store, nil, nil)
	_, err := svc.runtimeTokens(ctx)
	if !errors.Is(err, context.Canceled) || store.calls != 1 {
		t.Fatalf("cancellation lost: %v, calls %d", err, store.calls)
	}
}
