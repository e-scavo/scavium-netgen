package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestExclusivePayoutReservationBlocksOtherSendingIter95(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"exclusive_a_95", "exclusive_b_95"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(first) != 1 {
		t.Fatalf("first reservation: %v %v", first, err)
	}
	second, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(second) != 0 {
		t.Fatalf("second reservation must wait: %v %v", second, err)
	}
	if err := s.ReleaseUnsentClaim(ctx, first[0].ID); err != nil {
		t.Fatal(err)
	}
	next, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(next) != 1 {
		t.Fatalf("reservation after release: %v %v", next, err)
	}
}

func TestExclusivePayoutReservationBlocksAfterRestartIter95(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"restart_a_95", "restart_b_95"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(first) != 1 {
		t.Fatalf("first: %v %v", first, err)
	}
	// A second Store instance over the same database connection models a
	// different worker process observing the durable sending state.
	other := New(s.db)
	blocked, err := other.DequeueOneForPayout(ctx)
	if err != nil || len(blocked) != 0 {
		t.Fatalf("other worker reserved in-flight payout: %v %v", blocked, err)
	}
}
