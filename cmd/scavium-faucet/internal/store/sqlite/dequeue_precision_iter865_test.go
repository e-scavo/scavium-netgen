package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestLegacyDequeueSchedule865NanosecondBoundary(t *testing.T) {
	now := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name    string
		offset  time.Duration
		blocked bool
	}{
		{"future-nanosecond", time.Nanosecond, true},
		{"future-microsecond", 400 * time.Microsecond, true},
		{"exact-boundary", 0, false},
		{"past-nanosecond", -time.Nanosecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scheduled := now.Add(tc.offset)
			claim := domain.Claim{ID: "precision-865", NextAttemptAt: &scheduled}
			err := validateLegacyDequeueSchedule865(claim, now)
			if (err != nil) != tc.blocked {
				t.Fatalf("offset %v: err=%v", tc.offset, err)
			}
			if tc.blocked && !strings.Contains(err.Error(), claim.ID) {
				t.Fatalf("missing claim id: %v", err)
			}
		})
	}
	if err := validateLegacyDequeueSchedule865(domain.Claim{ID: "no-schedule"}, now); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyDequeueSchedule865RollbackOnFutureSelection(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("future-865")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	// A distant future schedule must remain queued. This exercises the public
	// entrypoint, while the unit test above covers the sub-millisecond edge.
	future := time.Now().UTC().Add(time.Hour)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, formatTime(future), claim.ID); err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if err != nil || len(claims) != 0 {
		t.Fatalf("future claim reserved: %v, %v", claims, err)
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != domain.ClaimStatusQueued {
		t.Fatalf("queue mutated: %v, %v", got, err)
	}
}
