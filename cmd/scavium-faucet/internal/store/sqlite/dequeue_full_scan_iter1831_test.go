package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The legacy batch lane must compare every queued timestamp in Go, including
// RFC3339Nano offsets and nanoseconds straddling a second boundary. The SQL
// scan order is deliberately by ID and must not influence the winner.
func TestLegacyDequeue1831OldestAcrossSecondAndOffset(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-1831", "b-1831", "c-1831"} {
		claim := testClaim(id)
		claim.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
	}
	timestamps := map[string]string{
		"a-1831": "2026-01-01T00:00:01.000000001Z",
		"b-1831": "2025-12-31T19:00:00.999999999-05:00",
		"c-1831": "2026-01-01T01:00:01.000000000+01:00",
	}
	for id, stamp := range timestamps {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, stamp, stamp, id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DequeueBatch(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "b-1831" {
		t.Fatalf("expected oldest b-1831, got %+v", got)
	}
	for _, id := range []string{"a-1831", "c-1831"} {
		claim, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if claim.Status != domain.ClaimStatusQueued {
			t.Fatalf("%s unexpectedly transitioned to %s", id, claim.Status)
		}
	}
}

// A ready claim must never be reserved if a different queued row contains
// malformed chronological evidence. Inventory validation is fail-closed and
// must not stop as soon as a valid candidate is found.
func TestLegacyDequeue1832MalformedLaterInventoryBlocksReservation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-ready-1832", "z-invalid-1832"} {
		claim := testClaim(id)
		claim.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at = ? WHERE id = ?`, "not-a-timestamp", "z-invalid-1832"); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueBatch(ctx, 1)
	if err == nil || len(got) != 0 {
		t.Fatalf("malformed inventory must block dequeue: claims=%+v err=%v", got, err)
	}
	claim, err := s.GetClaim(ctx, "a-ready-1832")
	if err != nil {
		t.Fatal(err)
	}
	if claim.Status != domain.ClaimStatusQueued {
		t.Fatalf("ready claim mutated despite malformed inventory: %s", claim.Status)
	}
}
