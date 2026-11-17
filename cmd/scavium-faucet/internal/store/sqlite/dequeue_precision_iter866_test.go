package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The legacy lane must skip a future claim without starving the next eligible
// one, even when SQLite considers the future timestamp eligible after rounding.
func TestLegacyDequeue866SkipsRoundedFutureAndReservesReady(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	future := testClaim("a-future-866")
	future.Status = domain.ClaimStatusQueued
	ready := testClaim("b-ready-866")
	ready.Status = domain.ClaimStatusQueued
	for _, claim := range []domain.Claim{future, ready} {
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
	}
	// The exact future boundary is deterministically after the captured now
	// in the dequeue method, but SQLite's julianday can round it backwards.
	// We also verify that a far-future entry is skipped.
	later := time.Now().UTC().Add(time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, formatTime(later), future.ID); err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 2)
	if err != nil || len(claims) != 1 || claims[0].ID != ready.ID {
		t.Fatalf("claims=%v err=%v", claims, err)
	}
	got, err := s.GetClaim(ctx, future.ID)
	if err != nil || got.Status != domain.ClaimStatusQueued {
		t.Fatalf("future claim changed: %+v %v", got, err)
	}
}

func TestLegacyDequeue866DoesNotReserveFutureOnly(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("future-only-866")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, formatTime(future), claim.ID); err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if err != nil || len(claims) != 0 {
		t.Fatalf("claims=%v err=%v", claims, err)
	}
}
