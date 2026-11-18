package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter996/997: cancellation must not reserve a queued claim, including when
// a second worker attempts the same reservation afterwards.
func TestExclusiveReservation996CancelledContextPreservesQueue(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("reservation_cancel_996")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if got, err := s.DequeueOneForPayout(canceled); !errors.Is(err, context.Canceled) || len(got) != 0 {
		t.Fatalf("cancelled reservation: claims=%v err=%v", got, err)
	}
	other := New(s.db)
	got, err := other.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != claim.ID {
		t.Fatalf("cancellation consumed durable queue: claims=%v err=%v", got, err)
	}
}

func TestExclusiveReservation997NilContextDoesNotMutateQueue(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	claim := testClaim("reservation_nil_997")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(context.Background(), claim); err != nil {
		t.Fatal(err)
	}
	if got, err := s.DequeueOneForPayout(nil); err == nil || len(got) != 0 {
		t.Fatalf("nil context must be rejected: %v %v", got, err)
	}
	got, err := s.DequeueOneForPayout(context.Background())
	if err != nil || len(got) != 1 || got[0].ID != claim.ID {
		t.Fatalf("nil context consumed durable queue: claims=%v err=%v", got, err)
	}
}
