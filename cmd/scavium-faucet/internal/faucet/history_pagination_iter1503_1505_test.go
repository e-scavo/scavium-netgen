package faucet

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type historyProbe1503 struct {
	domain.ClaimStore
	calls     int
	requested int
	cancel    context.CancelFunc
}

func (s *historyProbe1503) ListClaimsByAddress(_ context.Context, _ common.Address, limit int) ([]domain.Claim, error) {
	s.calls++
	s.requested = limit
	if s.cancel != nil {
		s.cancel()
	}
	return nil, nil
}
func TestIter1503LegacyHistoryOffsetOverflow(t *testing.T) {
	store := &historyProbe1503{}
	svc := NewPersistentReadService(config.Config{}, store, nil, nil)
	_, err := svc.AddressHistory(context.Background(), common.Address{}, 100, math.MaxInt)
	if err == nil || !strings.Contains(err.Error(), "pagination range") || store.calls != 0 {
		t.Fatalf("overflow err=%v calls=%d", err, store.calls)
	}
}
func TestIter1504HistoryCanceledBeforeStore(t *testing.T) {
	store := &historyProbe1503{}
	svc := NewPersistentReadService(config.Config{}, store, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.AddressHistory(ctx, common.Address{}, 25, 0)
	if !errors.Is(err, context.Canceled) || store.calls != 0 {
		t.Fatalf("cancel err=%v calls=%d", err, store.calls)
	}
}
func TestIter1505HistoryCanceledDuringStore(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := &historyProbe1503{cancel: cancel}
	svc := NewPersistentReadService(config.Config{}, store, nil, nil)
	_, err := svc.AddressHistory(ctx, common.Address{}, 25, 0)
	if !errors.Is(err, context.Canceled) || store.calls != 1 {
		t.Fatalf("cancel err=%v calls=%d", err, store.calls)
	}
}
func TestIter1505LegacyHistoryNormalLimit(t *testing.T) {
	store := &historyProbe1503{}
	svc := NewPersistentReadService(config.Config{}, store, nil, nil)
	result, err := svc.AddressHistory(context.Background(), common.Address{}, 25, 7)
	if err != nil || store.requested != 33 || result.Pagination.Offset != 7 {
		t.Fatalf("err=%v requested=%d result=%+v", err, store.requested, result.Pagination)
	}
}

type pagedHistoryProbe1506 struct {
	domain.ClaimStore
	calls  int
	cancel context.CancelFunc
}

func (s *pagedHistoryProbe1506) ListClaimsByAddressPage(_ context.Context, _ common.Address, _, _ int) ([]domain.Claim, error) {
	s.calls++
	if s.cancel != nil {
		s.cancel()
	}
	return nil, nil
}
func TestIter1506PagedHistoryCanceledDuringStore(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	store := &pagedHistoryProbe1506{cancel: cancel}
	svc := NewPersistentReadService(config.Config{}, store, nil, nil)
	_, err := svc.AddressHistory(ctx, common.Address{}, 25, 0)
	if !errors.Is(err, context.Canceled) || store.calls != 1 {
		t.Fatalf("err=%v calls=%d", err, store.calls)
	}
}
func TestIter1507HistoryBoundaryWithoutOverflow(t *testing.T) {
	store := &historyProbe1503{}
	svc := NewPersistentReadService(config.Config{}, store, nil, nil)
	_, err := svc.AddressHistory(context.Background(), common.Address{}, 25, math.MaxInt-26)
	if err != nil || store.calls != 1 || store.requested != math.MaxInt {
		t.Fatalf("err=%v calls=%d requested=%d", err, store.calls, store.requested)
	}
}
