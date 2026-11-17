package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Legacy request timestamps may have different RFC3339 offsets; all
// administrative and address-scoped ordering must compare instants.
func TestAdminChronology858ClaimListingsAndLatest(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	address := testClaim("chronology858_address").Address
	for _, tc := range []struct{ id, created, updated string }{
		{"chronology858_old", "2026-11-17T13:00:00+03:00", "2026-11-17T13:00:00+03:00"},
		{"chronology858_new", "2026-11-17T11:00:00Z", "2026-11-17T11:00:00Z"},
	} {
		claim := testClaim(tc.id)
		claim.Address = address
		claim.TokenID = "chronology858"
		claim.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, tc.created, tc.updated, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	admin, err := s.ListAdminClaims(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(admin) < 2 || admin[0].ID != "chronology858_new" {
		t.Fatalf("admin order: %+v", admin)
	}
	addressClaims, err := s.ListClaimsByAddressPage(ctx, address, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(addressClaims) < 2 || addressClaims[0].ID != "chronology858_new" {
		t.Fatalf("address order: %+v", addressClaims)
	}
	queue, err := s.ListAdminQueueClaims(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(queue) < 2 || queue[0].ID != "chronology858_new" {
		t.Fatalf("queue order: %+v", queue)
	}
	latest, err := s.LastClaimByAddress(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	if latest.ID != "chronology858_new" {
		t.Fatalf("latest address: %s", latest.ID)
	}
	latestToken, err := s.LastClaimByAddressAndToken(ctx, address, "chronology858")
	if err != nil {
		t.Fatal(err)
	}
	if latestToken.ID != "chronology858_new" {
		t.Fatalf("latest token: %s", latestToken.ID)
	}
}
