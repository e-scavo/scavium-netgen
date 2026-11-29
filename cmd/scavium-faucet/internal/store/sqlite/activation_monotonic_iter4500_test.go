package sqlite

import (
	"testing"
	"time"
)

func TestActivation4500MonotonicFutureVersion(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	future := now.Add(72 * time.Hour)
	got := monotonicActivationVersion4500(now, future)
	if !got.After(future) {
		t.Fatalf("activation version regressed: %s <= %s", got, future)
	}
	if got != future.Add(time.Nanosecond) {
		t.Fatalf("unexpected future version: %s", got)
	}
	if got := monotonicActivationVersion4500(now, now.Add(-time.Hour)); !got.Equal(now) {
		t.Fatalf("ordinary version changed: %s", got)
	}
	if got := monotonicActivationVersion4500(now, now); !got.After(now) {
		t.Fatalf("equal version not advanced: %s", got)
	}
}
