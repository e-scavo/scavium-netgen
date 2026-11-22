package faucet

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1905: read-only services without a claim store must not panic on lookup.
func TestParity1905PersistentNilStoreGetClaim(t *testing.T) {
	svc := &PersistentReadService{}
	response, found, err := svc.GetClaim(context.Background(), "missing")
	if err != nil || found || response.ID != "" {
		t.Fatalf("unexpected nil-store lookup: found=%v response=%+v err=%v", found, response, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, found, err = svc.GetClaim(ctx, "missing")
	if found || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled nil-store lookup: found=%v err=%v", found, err)
	}
}

// Iter1903: cancellation takes priority over empty in-memory history.
func TestParity1903InMemoryCanceledHistory(t *testing.T) {
	svc := NewInMemoryReadService(persistentTestConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.AddressHistory(ctx, common.Address{}, 10, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
