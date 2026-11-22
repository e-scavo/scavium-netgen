package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
)

// A nil amount is persisted as zero, so an idempotent replay must compare
// the normalized amount rather than the caller's optional representation.
func TestIter1650NilAmountIdempotentReplay(t *testing.T) {
	for _, nilFirst := range []bool{true, false} {
		t.Run(map[bool]string{true: "nil_first", false: "zero_first"}[nilFirst], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			first := testClaim("iter1650-first")
			first.AmountWei = big.NewInt(0)
			if nilFirst {
				first.AmountWei = nil
			}
			saved, err := s.CreateClaimWithIdempotency(ctx, first, "iter1650-key-"+map[bool]string{true: "nil", false: "zero"}[nilFirst])
			if err != nil {
				t.Fatal(err)
			}
			replay := testClaim("iter1650-replay")
			replay.AmountWei = big.NewInt(0)
			if !nilFirst {
				replay.AmountWei = nil
			}
			existing, err := s.CreateClaimWithIdempotency(ctx, replay, "iter1650-key-"+map[bool]string{true: "nil", false: "zero"}[nilFirst])
			if err != nil {
				t.Fatalf("nil-to-zero replay rejected: %v", err)
			}
			if existing.ID != saved.ID {
				t.Fatalf("replay created a new claim: %s vs %s", existing.ID, saved.ID)
			}
		})
	}
}

// Normalizing absent zero must not make distinct nonzero payouts replayable.
func TestIter1651NilAmountDoesNotMatchNonzeroReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	first := testClaim("iter1651-first")
	first.AmountWei = nil
	if _, err := s.CreateClaimWithIdempotency(ctx, first, "iter1651-key"); err != nil {
		t.Fatal(err)
	}
	replay := testClaim("iter1651-replay")
	replay.AmountWei = big.NewInt(1)
	if _, err := s.CreateClaimWithIdempotency(ctx, replay, "iter1651-key"); err == nil {
		t.Fatal("nonzero payout accepted under zero-amount idempotency key")
	}
	if _, err := s.GetClaim(ctx, replay.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("conflicting payout persisted: %v", err)
	}
}
