package sqlite

import (
	"strings"
	"testing"
	"time"
)

// The reservation instant is fixed before inventory inspection. A row with
// lifecycle evidence later than that instant must not become eligible merely
// because a slow scan crosses the row's timestamp.
func TestDequeue1674FixedReservationClock(t *testing.T) {
	now := time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)
	c := testClaim("clock1674")
	c.CreatedAt = now.Add(-time.Second)
	c.UpdatedAt = now.Add(time.Nanosecond)
	if err := validateLegacyQueuedClaim869(c, now); err == nil || !strings.Contains(err.Error(), "future") {
		t.Fatalf("future update accepted at reservation instant: %v", err)
	}
	c.UpdatedAt = now
	if err := validateLegacyQueuedClaim869(c, now); err != nil {
		t.Fatalf("update at reservation instant rejected: %v", err)
	}
	c.CreatedAt = now.Add(time.Nanosecond)
	c.UpdatedAt = c.CreatedAt
	if err := validateLegacyQueuedClaim869(c, now); err == nil || !strings.Contains(err.Error(), "future") {
		t.Fatalf("future creation accepted: %v", err)
	}
}
