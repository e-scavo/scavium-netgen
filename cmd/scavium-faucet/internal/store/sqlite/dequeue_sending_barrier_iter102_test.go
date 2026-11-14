package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A single legacy batch call must not bypass the global sending barrier.
func TestLegacyDequeueCapsBatchAtOne102(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"legacy102a", "legacy102b", "legacy102c"} {
		if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
			t.Fatal(err)
		}
	}
	batch, err := s.DequeueBatch(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 1 {
		t.Fatalf("reserved %d claims in a serialized lane", len(batch))
	}
	sending := 0
	for _, id := range []string{"legacy102a", "legacy102b", "legacy102c"} {
		claim, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if claim.Status == domain.ClaimStatusSending {
			sending++
		}
	}
	if sending != 1 {
		t.Fatalf("expected one sending claim, got %d", sending)
	}
	if next, err := s.DequeueOneForPayout(ctx); err != nil || len(next) != 0 {
		t.Fatalf("exclusive path bypassed legacy reservation: %v %v", next, err)
	}
	if next, err := s.DequeueBatch(ctx, 100); err == nil || len(next) != 0 {
		t.Fatalf("legacy path bypassed its own reservation: %v %v", next, err)
	}
}
