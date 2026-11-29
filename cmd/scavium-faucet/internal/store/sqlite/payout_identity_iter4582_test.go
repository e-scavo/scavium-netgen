package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestPayout4582MutationsRejectNonCanonicalClaimID(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("payout-4582")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	bad := " " + claim.ID + " "
	operations := []struct {
		name string
		run  func() error
	}{
		{"enqueue", func() error { return s.Enqueue(ctx, bad) }},
		{"ack", func() error { return s.Ack(ctx, bad, domain.Transaction{}) }},
		{"fail", func() error { return s.Fail(ctx, bad, "retry", 3) }},
	}
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			if err := op.run(); err == nil {
				t.Fatal("accepted noncanonical id")
			}
		})
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != claim.Status {
		t.Fatalf("claim changed: %+v %v", got, err)
	}
}
