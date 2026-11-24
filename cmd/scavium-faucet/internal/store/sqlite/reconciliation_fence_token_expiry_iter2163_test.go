package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter2163-2164: a fence token must carry an actual expiry returned by
// acquisition/renewal, not just an owner and a guessed generation. A caller
// may use an older expiry after a legitimate renewal (historical contract),
// but a token claiming an expiry later than the persisted lease is impossible
// and must not authorize a release, renewal, or guarded write.
func TestFence2163RejectsAbsentOrImpossibleTokenExpiry(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	live, err := s.AcquireReconciliationFence(ctx, "owner-2163", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		expiry time.Time
	}{
		{"missing", time.Time{}},
		{"future", live.ExpiresAt.Add(time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := *live
			bad.ExpiresAt = tc.expiry
			if _, err := s.RenewReconciliationFence(ctx, bad, time.Minute); err == nil {
				t.Fatal("renewed with invalid expiry")
			}
			if err := s.ReleaseReconciliationFence(ctx, bad); err == nil {
				t.Fatal("released with invalid expiry")
			}
			if err := s.validateReconciliationFenceRead321(ctx, bad); err == nil {
				t.Fatal("validated with invalid expiry")
			}
		})
	}
	if err := s.validateReconciliationFenceRead321(ctx, *live); err != nil {
		t.Fatalf("legitimate token rejected: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *live); err != nil {
		t.Fatalf("legitimate release rejected: %v", err)
	}
}

// Iter2164: renewal extends the durable expiry without rotating the epoch.
// Existing callers may still release with the original token; do not break
// that established handoff contract while rejecting impossible future tokens.
func TestFence2164OldTokenReleaseAfterRenewal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	original, err := s.AcquireReconciliationFence(ctx, "owner-2164", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := s.RenewReconciliationFence(ctx, *original, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !renewed.ExpiresAt.After(original.ExpiresAt) {
		t.Fatal("lease did not extend")
	}
	if err := s.ReleaseReconciliationFence(ctx, *original); err != nil {
		t.Fatalf("historical release rejected: %v", err)
	}
}
