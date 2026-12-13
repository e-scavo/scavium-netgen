package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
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
	cancel                 context.CancelFunc
	idempotencyLookupCalls int
	legacyLookupCalls      int
	publicLookupCalls      int
}

func (s *cancelingPersistentStore) GetClaimByIdempotencyKey(_ context.Context, _ string) (domain.Claim, error) {
	s.idempotencyLookupCalls++
	s.cancel()
	return domain.Claim{ID: "existing", Address: persistentTestAddress()}, nil
}
func (s *cancelingPersistentStore) GetClaim(_ context.Context, _ string) (domain.Claim, error) {
	s.legacyLookupCalls++
	s.cancel()
	return domain.Claim{ID: "existing", Address: persistentTestAddress()}, nil
}

// Override the optional reader too: embedding SQLite otherwise promotes its
// real lookup and bypasses the cancellation behavior this fake must exercise.
func (s *cancelingPersistentStore) GetClaimWithPublicPayment(_ context.Context, _ string) (domain.Claim, error) {
	s.publicLookupCalls++
	s.cancel()
	return domain.Claim{ID: "existing", Address: persistentTestAddress()}, nil
}

// Narrowing the method set retains a legacy reader without the optional public
// payment capability, while forwarding its required methods to the same fake.
type legacyCancelingClaimStore6569_6 struct {
	domain.ClaimStore
}

func TestIter1526PersistentIdempotencyCanceledDuringLookup(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fake := &cancelingPersistentStore{Store: store, cancel: cancel}
	svc.claims = fake
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "existing-key"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	if fake.idempotencyLookupCalls != 1 || fake.legacyLookupCalls != 0 || fake.publicLookupCalls != 0 || !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatalf("cancellation path: idempotency=%d legacy=%d public=%d context=%v", fake.idempotencyLookupCalls, fake.legacyLookupCalls, fake.publicLookupCalls, ctx.Err())
	}
}
func TestIter1527PersistentGetClaimCanceledDuringLookup(t *testing.T) {
	for _, publicReader := range []bool{false, true} {
		name := "legacy"
		if publicReader {
			name = "public_payment"
		}
		t.Run(name, func(t *testing.T) {
			store := openPersistentTestStore(t, "")
			defer store.Close()
			svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			fake := &cancelingPersistentStore{Store: store, cancel: cancel}
			if publicReader {
				svc.claims = fake
			} else {
				svc.claims = &legacyCancelingClaimStore6569_6{ClaimStore: fake}
			}
			if _, present := svc.claims.(publicPaymentClaimReader6488_24); present != publicReader {
				t.Fatalf("optional public reader=%v, want %v", present, publicReader)
			}
			_, found, err := svc.GetClaim(ctx, "existing")
			if found || !errors.Is(err, context.Canceled) {
				t.Fatalf("found=%v err=%v", found, err)
			}
			wantLegacy, wantPublic := 1, 0
			if publicReader {
				wantLegacy, wantPublic = 0, 1
			}
			if fake.legacyLookupCalls != wantLegacy || fake.publicLookupCalls != wantPublic || fake.idempotencyLookupCalls != 0 || !errors.Is(ctx.Err(), context.Canceled) {
				t.Fatalf("cancellation path: legacy=%d public=%d idempotency=%d context=%v", fake.legacyLookupCalls, fake.publicLookupCalls, fake.idempotencyLookupCalls, ctx.Err())
			}
		})
	}
}
