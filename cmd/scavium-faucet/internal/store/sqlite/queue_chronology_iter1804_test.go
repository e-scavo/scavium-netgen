package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// A bounded administrative queue must not drop the most recently updated
// claim because SQLite julianday rounds submillisecond timestamps.
func TestAdminQueue1804NanosecondRecentWindow(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct{ id, stamp string }{
		{"queue1804_z_early", "2026-11-22T10:00:00.000000001Z"},
		{"queue1804_a_middle", "2026-11-22T11:00:00.000000002+01:00"},
		{"queue1804_b_latest", "2026-11-22T10:00:00.000000003Z"},
	} {
		c := testClaim(tc.id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListAdminQueueClaims(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "queue1804_b_latest" || got[1].ID != "queue1804_a_middle" {
		t.Fatalf("wrong bounded queue chronology: %+v", got)
	}
}
