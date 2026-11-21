package faucet

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"testing"
	"time"
)

func TestIter1524PersistentWalletChallengeCanceledBeforeClock(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc.now = func() time.Time { t.Fatal("clock called after cancellation"); return time.Time{} }
	_, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: persistentTestAddress()})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
func TestIter1525PersistentWalletChallengeCanceledByClock(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	svc.now = func() time.Time { cancel(); return persistentTestNow() }
	_, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: persistentTestAddress()})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
func TestIter1527PersistentGetClaimCanceledBeforeStore(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, found, err := svc.GetClaim(ctx, "any")
	if found || !errors.Is(err, context.Canceled) {
		t.Fatalf("found=%v err=%v", found, err)
	}
}

type cancelingPersistentStore struct {
	*sqlite.Store
	cancel context.CancelFunc
}

func (s *cancelingPersistentStore) GetClaimByIdempotencyKey(_ context.Context, _ string) (domain.Claim, error) {
	s.cancel()
	return domain.Claim{ID: "existing", Address: persistentTestAddress()}, nil
}
func (s *cancelingPersistentStore) GetClaim(_ context.Context, _ string) (domain.Claim, error) {
	s.cancel()
	return domain.Claim{ID: "existing", Address: persistentTestAddress()}, nil
}
func TestIter1526PersistentIdempotencyCanceledDuringLookup(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	svc.claims = &cancelingPersistentStore{Store: store, cancel: cancel}
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "existing-key"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
func TestIter1527PersistentGetClaimCanceledDuringLookup(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	svc.claims = &cancelingPersistentStore{Store: store, cancel: cancel}
	_, found, err := svc.GetClaim(ctx, "existing")
	if found || !errors.Is(err, context.Canceled) {
		t.Fatalf("found=%v err=%v", found, err)
	}
}
