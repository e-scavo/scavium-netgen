package faucet

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

// Iter1508: cancellation before a read must not produce a successful empty history.
func TestIter1508InMemoryHistoryCanceledBeforeRead(t *testing.T) {
	svc := NewInMemoryReadService(config.Config{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.AddressHistory(ctx, common.Address{}, 25, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

// Iter1509: a deadline-expired context must preserve its exact error identity.
func TestIter1509InMemoryHistoryExpiredDeadline(t *testing.T) {
	svc := NewInMemoryReadService(config.Config{})
	ctx, cancel := context.WithDeadline(context.Background(), (svc.now()).Add(-1))
	defer cancel()
	_, err := svc.AddressHistory(ctx, common.Address{}, 25, 0)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

// Iter1510: the compatibility path still returns normal pagination for live requests.
func TestIter1510InMemoryHistoryNormalEmptyPagination(t *testing.T) {
	svc := NewInMemoryReadService(config.Config{})
	got, err := svc.AddressHistory(context.Background(), common.Address{}, 12, 4)
	if err != nil || got.Pagination.Limit != 12 || got.Pagination.Offset != 0 || got.Pagination.HasMore || got.Pagination.Count != 0 {
		t.Fatalf("unexpected result: %+v, err=%v", got, err)
	}
}
