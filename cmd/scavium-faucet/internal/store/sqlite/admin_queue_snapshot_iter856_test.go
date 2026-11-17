package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Queue counts must be a partition of the same snapshot, even when persisted
// schedule values are malformed or use a non-UTC offset.
func TestAdminQueue856SingleSnapshotPartitionsInvalidSchedules(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ id, schedule string }{
		{"queue856_ready", "2026-11-17T13:00:00+02:00"},
		{"queue856_delayed", "2026-11-17T13:00:00Z"},
		{"queue856_invalid", "not-a-timestamp"},
	} {
		claim := testClaim(tc.id)
		claim.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, tc.schedule, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	counts, ready, delayed, _, _, _, err := s.AdminQueueCounts(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if counts[string(domain.ClaimStatusQueued)] != 3 || ready != 1 || delayed != 2 || ready+delayed != 3 {
		t.Fatalf("inconsistent queue snapshot: counts=%v ready=%d delayed=%d", counts, ready, delayed)
	}
}
