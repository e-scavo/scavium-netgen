package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestStrandedInventory1833ChronologyAndTieBreak(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct{ id, stamp string }{
		{"z1833", "2026-11-22T10:00:00.999999999Z"},
		{"a1833", "2026-11-22T11:00:01+01:00"},
		{"b1833", "2026-11-22T10:00:01Z"},
		{"old1833", "2026-11-22T04:59:59.999999999-05:00"},
	} {
		c := testClaim(tc.id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListStrandedSendingReservations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"old1833", "z1833", "a1833", "b1833"}
	if len(got) != len(want) {
		t.Fatalf("got %d entries", len(got))
	}
	for i, id := range want {
		if got[i].ClaimID != id {
			t.Fatalf("index %d: got %s want %s", i, got[i].ClaimID, id)
		}
	}
}

func TestStrandedInventory1834CorruptLaterRowFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"good1834", "bad1834"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at='not-a-timestamp' WHERE id='bad1834'`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ListStrandedSendingReservations(ctx); err == nil {
		t.Fatalf("accepted corrupt inventory: %+v", got)
	}
	c, err := s.GetClaim(ctx, "good1834")
	if err != nil {
		t.Fatal(err)
	}
	if c.Status != domain.ClaimStatusSending {
		t.Fatalf("inventory mutated: %s", c.Status)
	}
}
