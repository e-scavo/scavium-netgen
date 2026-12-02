package faucet

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// SQLite is authoritative on timestamp validity. A rejection from its
// transactional writer must not be relabeled as an exhausted daily budget.
func TestIter5599FutureTimestampWriterRejectionIsNotBudgetExceeded(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.DailyBudgetWei = big.NewInt(100)
	cfg.CooldownSeconds = 0
	future := newPersistentTestService(t, store, cfg, time.Now().UTC().Add(2*time.Minute))
	ctx := context.Background()
	key := "future-5599"
	_, err := future.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: key})
	if !errors.Is(err, ErrClaimRejected) || errors.Is(err, ErrDailyBudgetExceeded) {
		t.Fatalf("timestamp rejection mislabeled as budget error: %v", err)
	}
	var claimErr *ClaimError
	if !errors.As(err, &claimErr) || claimErr.Reason != "invalid_claim_timestamp" {
		t.Fatalf("unexpected timestamp error: %v", err)
	}
	if _, err := store.GetClaimByIdempotencyKey(ctx, key); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("invalid claim must not be committed: %v", err)
	}
	current := newPersistentTestService(t, store, cfg, time.Now().UTC())
	if _, err := current.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: key}); err != nil {
		t.Fatalf("corrected retry must succeed with same idempotency key: %v", err)
	}
}
