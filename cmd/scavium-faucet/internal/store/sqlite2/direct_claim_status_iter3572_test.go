package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestClaim3572DirectWriterRejectsUnknownStatusWithoutPersistence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "direct-3572.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	bad := testClaim("direct-invalid-3572")
	bad.Status = domain.ClaimStatus("unrecognized-state")
	if _, err := s.CreateClaimWithIdempotency(ctx, bad, "direct-invalid-3572"); err == nil {
		t.Fatal("invalid status accepted")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM requests WHERE id=?`, bad.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid request persisted: %d %v", count, err)
	}
	good := testClaim("direct-valid-3572")
	if _, err := s.CreateClaimWithIdempotency(ctx, good, "direct-valid-3572"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetClaim(ctx, good.ID); err != nil {
		t.Fatal(err)
	}
}
