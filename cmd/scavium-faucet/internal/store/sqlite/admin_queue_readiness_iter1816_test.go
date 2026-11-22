package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestAdminQueue1816NanosecondRetryBoundaryAndOffsets(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		id, stamp string
		ready     bool
	}{
		{"retry1816_future", "2026-11-22T12:00:00.000000001Z", false},
		{"retry1816_past_offset", "2026-11-22T06:59:59.999999999-05:00", true},
		{"retry1816_equal", "2026-11-22T12:00:00Z", true},
		{"retry1816_bad", "not-a-time", false},
	}
	for _, tc := range cases {
		c := testClaim(tc.id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	_, ready, delayed, _, _, _, err := s.AdminQueueCounts(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if ready != 2 || delayed != 2 {
		t.Fatalf("ready=%d delayed=%d, want 2 and 2", ready, delayed)
	}
}

// Iter1817: dashboard readiness must agree with exact retry instants at a
// rollover, without counting non-queued statuses as ready or delayed.
func TestAdminQueue1817SecondRolloverAndStatusIsolation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Date(2026, 11, 22, 12, 0, 1, 0, time.UTC)
	cases := []struct{ id, status, stamp string }{
		{"retry1817_early", string(domain.ClaimStatusQueued), "2026-11-22T12:00:00.999999999Z"},
		{"retry1817_late", string(domain.ClaimStatusQueued), "2026-11-22T12:00:01.000000001Z"},
		{"retry1817_offset", string(domain.ClaimStatusQueued), "2026-11-22T07:00:01-05:00"},
		{"retry1817_sending", string(domain.ClaimStatusSending), "2026-11-22T12:00:01.000000001Z"},
	}
	for _, tc := range cases {
		c := testClaim(tc.id)
		c.Status = domain.ClaimStatus(tc.status)
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, tc.stamp, tc.id); err != nil {
			t.Fatal(err)
		}
	}
	counts, ready, delayed, inFlight, _, _, err := s.AdminQueueCounts(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if ready != 2 || delayed != 1 || inFlight != 1 || counts[string(domain.ClaimStatusQueued)] != 3 {
		t.Fatalf("counts=%v ready=%d delayed=%d inFlight=%d", counts, ready, delayed, inFlight)
	}
}
