package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestFailTransactionCannotCloseUnsentReservationIter106(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("unsent_failure_guard_106")
	claim.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.FailTransaction(ctx, claim.ID, "watcher timeout"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected sent-only guard, got %v", err)
	}
	stored, err := s.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != domain.ClaimStatusSending {
		t.Fatalf("sending reservation was changed: %+v", stored)
	}
}
