package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestLegacyDequeueRejectsSendingWithoutJournal100(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"sending_100", "queued_100"} {
		c := testClaim(id)
		if id == "sending_100" {
			c.Status = domain.ClaimStatusSending
		} else {
			c.Status = domain.ClaimStatusQueued
		}
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []int{1, 3} {
		batch, err := s.DequeueBatch(ctx, n)
		if err == nil || len(batch) != 0 {
			t.Fatalf("batch size %d bypassed sending barrier: %v %v", n, batch, err)
		}
		c, err := s.GetClaim(ctx, "queued_100")
		if err != nil || c.Status != domain.ClaimStatusQueued {
			t.Fatalf("queued claim changed: %v %v", c.Status, err)
		}
	}
	if err := s.ReleaseUnsentClaim(ctx, "sending_100"); err != nil {
		t.Fatal(err)
	}
	batch, err := s.DequeueBatch(ctx, 1)
	if err != nil || len(batch) != 1 {
		t.Fatalf("expected reservation after safe release: %v %v", batch, err)
	}
}
