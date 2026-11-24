package admin

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2356: SQLite sorts claims by created_at DESC, id DESC. The memory
// implementation must not expose nondeterministic map iteration to pagination.
func TestClaims2356StableOrderingAndPageBoundaries(t *testing.T) {
	s := NewInMemoryAdminService()
	now := time.Now().UTC()
	for _, id := range []string{"a", "c", "b"} {
		c := testClaim(id, domain.ClaimStatusQueued)
		c.CreatedAt = now
		s.AddClaim(c)
	}
	for i := 0; i < 10; i++ {
		got, err := s.ListClaims(context.Background(), 2, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 || got[0].ID != "b" || got[1].ID != "a" {
			t.Fatalf("iteration %d: %#v", i, got)
		}
	}
	got, err := s.ListClaims(context.Background(), 1, math.MaxInt)
	if err != nil || len(got) != 0 {
		t.Fatalf("extreme offset: %v %v", got, err)
	}
	got, err = s.ListClaims(context.Background(), 0, 0)
	if err != nil || len(got) != 3 {
		t.Fatalf("default limit: %v %v", got, err)
	}
}

// Iter2357-2358: a canceled or absent context must not return successful
// in-memory reads when the persistent backend would reject the same request.
func TestAdmin2357ClaimAndCampaignReadCancellation(t *testing.T) {
	s := NewInMemoryAdminService()
	s.AddClaim(testClaim("one", domain.ClaimStatusQueued))
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, ctx := range []context.Context{nil, canceled} {
		_, err := s.ListClaims(ctx, 1, 0)
		if err == nil {
			t.Fatal("ListClaims accepted invalid context")
		}
		_, ok, err := s.GetClaim(ctx, "one")
		if err == nil || ok {
			t.Fatalf("GetClaim accepted invalid context: %v %v", ok, err)
		}
		_, err = s.ListCampaigns(ctx, 1, 0)
		if err == nil {
			t.Fatal("ListCampaigns accepted invalid context")
		}
		if ctx != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	}
}
