package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestIter1528CreateClaimWriterCancellationAfterClock(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	svc.now = func() time.Time { cancel(); return persistentTestNow() }
	_, err := svc.createClaim(ctx, domain.Claim{ID: "canceled-clock"}, "", nil, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
	_, err = store.GetClaim(context.Background(), "canceled-clock")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unexpected claim after cancellation: %v", err)
	}
}

type cancelingNotFoundStore struct {
	domain.ClaimStore
	cancel context.CancelFunc
}

func (s *cancelingNotFoundStore) GetClaim(ctx context.Context, id string) (domain.Claim, error) {
	s.cancel()
	return domain.Claim{}, domain.ErrNotFound
}
func (s *cancelingNotFoundStore) GetClaimByIdempotencyKey(ctx context.Context, key string) (domain.Claim, error) {
	s.cancel()
	return domain.Claim{}, domain.ErrNotFound
}

func TestIter1530GetClaimCanceledDuringNotFoundLookup(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	svc.claims = &cancelingNotFoundStore{ClaimStore: store, cancel: cancel}
	_, found, err := svc.GetClaim(ctx, "missing")
	if found || !errors.Is(err, context.Canceled) {
		t.Fatalf("found=%v err=%v", found, err)
	}
}

type cancelingMissingIdempotencyStore struct {
	*sqlite.Store
	cancel context.CancelFunc
}

func (s *cancelingMissingIdempotencyStore) GetClaimByIdempotencyKey(ctx context.Context, key string) (domain.Claim, error) {
	s.cancel()
	return domain.Claim{}, domain.ErrNotFound
}
func TestIter1531IdempotencyMissingLookupCanceledBeforeNewClaim(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	svc.claims = &cancelingMissingIdempotencyStore{Store: store, cancel: cancel}
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "missing-key"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled, got %v", err)
	}
}

// cancelingBudgetPolicyStore reproduces a storage adapter that returns a valid
// runtime policy after its caller has canceled. The service must not proceed
// to a claim write based on that stale successful response.
type cancelingBudgetPolicyStore struct {
	*sqlite.Store
	cancel context.CancelFunc
}

func (s *cancelingBudgetPolicyStore) GetRuntimePolicy(ctx context.Context) (domain.RuntimePolicy, error) {
	s.cancel()
	return domain.RuntimePolicy{}, nil
}

func TestIter1529CreateClaimBudgetPolicyCanceledBeforeWrite(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.claims = &cancelingBudgetPolicyStore{Store: store, cancel: cancel}
	_, err := svc.createClaim(ctx, domain.Claim{ID: "canceled-budget-policy"}, "", nil, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled, got %v", err)
	}
	_, err = store.GetClaim(context.Background(), "canceled-budget-policy")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unexpected claim after cancellation: %v", err)
	}
}

func TestIter1532RuntimePolicyCanceledWithoutProvider(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	// The embedded ClaimStore deliberately hides the optional policy interface.
	svc.claims = &cancelingNotFoundStore{ClaimStore: store}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.runtimePolicy(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled without policy provider, got %v", err)
	}
}

func TestIter1533RuntimePolicyCanceledByProvider(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.claims = &cancelingBudgetPolicyStore{Store: store, cancel: cancel}
	_, err := svc.runtimePolicy(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context canceled after policy provider success, got %v", err)
	}
}
