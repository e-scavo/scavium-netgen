package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter1520PersistentCanceledBeforeValidation(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := service.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress()})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestIter1521PersistentCanceledDuringIDGeneration(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	service.SetClaimIDGenerator(func() (string, error) { cancel(); return "cancelled-id", nil })
	_, err := service.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress()})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if _, err := store.GetClaim(context.Background(), "cancelled-id"); err == nil {
		t.Fatal("canceled claim persisted")
	}
}

func TestIter1523InMemoryCanceledDuringClockDoesNotCommitClaim(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithCancel(context.Background())
	service.now = func() time.Time { cancel(); return time.Now().UTC() }
	_, err := service.CreateClaim(ctx, ClaimRequest{Address: common.Address{1}, IdempotencyKey: "cancelled-clock"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if len(service.claimsByID) != 0 || len(service.claimIDsByIdem) != 0 {
		t.Fatal("canceled claim changed state")
	}
}
