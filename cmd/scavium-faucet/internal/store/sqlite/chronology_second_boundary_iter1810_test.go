package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// SQLite unixepoch() rounds fractions >= .9995 to the next second. The
// original 1802-1809 sort could therefore reverse adjacent second-boundary
// records even though it preserved nanoseconds within a single second.
func TestClaimChronology1810SecondBoundaryAndOffset(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	address := testClaim("chronology1810_address").Address
	for _, tc := range []struct{ id, stamp string }{
		{"chronology1810_before", "2026-11-22T10:00:00.999999999Z"},
		{"chronology1810_after", "2026-11-22T11:00:01.000000001+01:00"},
		{"chronology1810_middle", "2026-11-22T10:00:01Z"},
	} {
		c := testClaim(tc.id)
		c.Address = address
		c.TokenID = "chronology1810"
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, tc.stamp, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListClaimsByAddressPage(ctx, address, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"chronology1810_after", "chronology1810_middle", "chronology1810_before"}
	if len(got) != 3 {
		t.Fatalf("got %d", len(got))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("index %d: got %s want %s", i, got[i].ID, id)
		}
	}
}
