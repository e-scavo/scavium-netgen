package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestIter5731RateLimitSnapshotRejectsFutureBucketEvidence(t *testing.T) {
	for _, which := range []string{"updated", "created"} {
		t.Run(which, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC)
			start := now.Truncate(24 * time.Hour)
			created, updated := now, now.Add(time.Minute)
			if which == "created" {
				created = now.Add(time.Minute)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO rate_limits (limit_key,window_start,window_seconds,count,created_at,updated_at) VALUES (?,?,?,?,?,?)`, "scope5731-"+which, formatTime(start), int64(86400), int64(1), formatTime(created), formatTime(updated)); err != nil {
				t.Fatal(err)
			}
			limited, _, err := s.RateLimitExceededAt(ctx, "scope5731-"+which, 1, 24*time.Hour, now)
			if err == nil {
				t.Fatalf("future %s evidence accepted, limited=%v", which, limited)
			}
		})
	}
}

func TestIter5733RateLimitSnapshotAcceptsContemporaneousEvidence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC)
	start := now.Truncate(24 * time.Hour)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO rate_limits (limit_key,window_start,window_seconds,count,created_at,updated_at) VALUES (?,?,?,?,?,?)`, "scope5733", formatTime(start), int64(86400), int64(1), formatTime(now.Add(-time.Minute)), formatTime(now)); err != nil {
		t.Fatal(err)
	}
	limited, until, err := s.RateLimitExceededAt(ctx, "scope5733", 1, 24*time.Hour, now)
	if err != nil || !limited || !until.Equal(start.Add(24*time.Hour)) {
		t.Fatalf("valid evidence rejected: %v %v %v", limited, until, err)
	}
	next, _, err := s.RateLimitExceededAt(ctx, "scope5733", 1, 24*time.Hour, now.Add(24*time.Hour))
	if err != nil || next {
		t.Fatalf("next window polluted: %v %v", next, err)
	}
}

// The authoritative writer may commit fractions of a second after the
// eligibility service captured its shared status clock. That is not corruption.
func TestIter5735RateLimitSnapshotAllowsBoundedWriterSkew(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC)
	start := now.Truncate(24 * time.Hour)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO rate_limits (limit_key,window_start,window_seconds,count,created_at,updated_at) VALUES (?,?,?,?,?,?)`, "scope5735", formatTime(start), int64(86400), int64(1), formatTime(now), formatTime(now.Add(200*time.Millisecond))); err != nil {
		t.Fatal(err)
	}
	limited, _, err := s.RateLimitExceededAt(ctx, "scope5735", 1, 24*time.Hour, now)
	if err != nil || !limited {
		t.Fatalf("normal short clock skew rejected: %v %v", limited, err)
	}
}
