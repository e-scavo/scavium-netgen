package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestDequeue1053ExactOldestEligibleAcrossHandles(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-1053", "b-1053"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for id, stamp := range map[string]string{"a-1053": "2026-01-01T00:00:00.123456789Z", "b-1053": "2026-01-01T00:00:00.123456788Z"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, stamp, stamp, id); err != nil {
			t.Fatal(err)
		}
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	claims, err := other.DequeueBatch(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 1 || claims[0].ID != "b-1053" {
		t.Fatalf("expected oldest b, got %+v", claims)
	}
}
