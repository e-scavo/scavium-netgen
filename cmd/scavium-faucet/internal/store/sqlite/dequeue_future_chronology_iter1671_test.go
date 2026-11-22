package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestDequeue1671RejectsFutureQueuedChronologyAtomically(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"ready1671", "future1671"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	future := formatTime(time.Now().UTC().Add(24 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, future, future, "future1671"); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueBatch(ctx, 1)
	if err == nil || !strings.Contains(err.Error(), "chronology") || len(got) != 0 {
		t.Fatalf("future queued claim accepted: claims=%v err=%v", got, err)
	}
	for _, id := range []string{"ready1671", "future1671"} {
		c, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if c.Status != domain.ClaimStatusQueued {
			t.Fatalf("%s mutated to %s", id, c.Status)
		}
	}
}

func TestDequeue1672RejectsFutureUpdateWithPastCreation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("future-update1672")
	c.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	future := formatTime(time.Now().UTC().Add(time.Hour))
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, future, c.ID); err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if err == nil || !strings.Contains(err.Error(), "chronology") || len(claims) != 0 {
		t.Fatalf("future update accepted: %v %v", claims, err)
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued {
		t.Fatalf("mutated: %s", got.Status)
	}
}
