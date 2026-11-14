package faucet

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type noIdempotencyClaimStoreIter42 struct {
	domain.ClaimStore
	writes int
}

func (s *noIdempotencyClaimStoreIter42) CreateClaim(_ context.Context, claim domain.Claim) (domain.Claim, error) {
	s.writes++
	return claim, nil
}

func TestPersistentClaimIdempotencyRequiresAtomicStoreIter42(t *testing.T) {
	store := &noIdempotencyClaimStoreIter42{}
	service := NewPersistentReadService(config.Config{}, store, nil, nil)
	claim := domain.Claim{ID: "iter42", AmountWei: big.NewInt(1)}
	_, err := service.createClaim(context.Background(), claim, "retry-key", nil, "")
	if err == nil || !strings.Contains(err.Error(), "atomic claim idempotency unavailable") {
		t.Fatalf("expected fail-closed idempotency capability error, got %v", err)
	}
	if store.writes != 0 {
		t.Fatalf("legacy claim writer called %d times", store.writes)
	}
	_, err = service.createClaim(context.Background(), claim, "", nil, "")
	if err != nil || store.writes != 1 {
		t.Fatalf("legacy claim without idempotency: writes=%d err=%v", store.writes, err)
	}
}
