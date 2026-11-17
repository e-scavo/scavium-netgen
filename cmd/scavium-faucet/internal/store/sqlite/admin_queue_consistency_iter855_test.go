package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Time-zone offsets and fractional RFC3339 timestamps must be compared as
// instants, not lexicographically. This also keeps ready+delayed equal to queued.
func TestAdminQueue855CountsCompareInstants(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	cases := []struct{ id, next string }{
		{"offset_ready_855", "2026-11-17T13:00:00+02:00"},
		{"offset_delayed_855", "2026-11-17T11:30:00-01:00"},
		{"fraction_delayed_855", "2026-11-17T12:00:00.5Z"},
	}
	for _, tc := range cases {
		c := testClaim(tc.id)
		c.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatalf("create %s: %v", tc.id, err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, tc.next, tc.id); err != nil {
			t.Fatalf("set next %s: %v", tc.id, err)
		}
	}
	counts, ready, delayed, _, _, _, err := s.AdminQueueCounts(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if counts[string(domain.ClaimStatusQueued)] != 3 || ready != 1 || delayed != 2 {
		t.Fatalf("queue counts: %#v ready=%d delayed=%d; want queued=3 ready=1 delayed=2", counts, ready, delayed)
	}
}

func TestAdminQueue855ReadBoundaries(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name  string
		store *Store
		ctx   context.Context
	}{
		{"nil-store", nil, context.Background()},
		{"uninitialized-store", &Store{}, context.Background()},
		{"nil-context", s, nil},
		{"cancelled-context", s, cancelled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.store.ListAdminClaims(tc.ctx, 10, 0); err == nil {
				t.Fatal("ListAdminClaims accepted invalid boundary")
			}
			if _, err := tc.store.AdminClaimCounts(tc.ctx); err == nil {
				t.Fatal("AdminClaimCounts accepted invalid boundary")
			}
			if _, _, _, _, _, _, err := tc.store.AdminQueueCounts(tc.ctx, time.Now()); err == nil {
				t.Fatal("AdminQueueCounts accepted invalid boundary")
			}
			if _, err := tc.store.ListAdminQueueClaims(tc.ctx, 10); err == nil {
				t.Fatal("ListAdminQueueClaims accepted invalid boundary")
			}
		})
	}
}
