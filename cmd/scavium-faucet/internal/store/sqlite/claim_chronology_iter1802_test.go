package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// SQLite julianday() rounds sub-millisecond timestamps. Claim ordering must
// preserve nanoseconds, including legacy rows with explicit timezone offsets.
func TestClaimChronology1802NanosecondOrdering(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	address := testClaim("chronology1802_address").Address
	for _, tc := range []struct{ id, created string }{
		{"chronology1802_a", "2026-11-22T10:00:00.000000001Z"},
		{"chronology1802_z", "2026-11-22T10:00:00.000000002Z"},
		{"chronology1802_offset", "2026-11-22T11:00:00.000000003+01:00"},
	} {
		claim := testClaim(tc.id)
		claim.Address = address
		claim.TokenID = "chronology1802"
		claim.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, tc.created, tc.created, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name string
		list func() ([]domain.Claim, error)
	}{
		{"address", func() ([]domain.Claim, error) { return s.ListClaimsByAddressPage(ctx, address, 10, 0) }},
		{"admin", func() ([]domain.Claim, error) { return s.ListAdminClaims(ctx, 10, 0) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.list()
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"chronology1802_offset", "chronology1802_z", "chronology1802_a"}
			if len(got) < 3 {
				t.Fatalf("got %d claims", len(got))
			}
			for i, id := range want {
				if got[i].ID != id {
					t.Fatalf("position %d: got %s want %s", i, got[i].ID, id)
				}
			}
		})
	}
	latest, err := s.LastClaimByAddress(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	if latest.ID != "chronology1802_offset" {
		t.Fatalf("latest address: %s", latest.ID)
	}
	latest, err = s.LastClaimByAddressAndToken(ctx, address, "chronology1802")
	if err != nil {
		t.Fatal(err)
	}
	if latest.ID != "chronology1802_offset" {
		t.Fatalf("latest token: %s", latest.ID)
	}
}
