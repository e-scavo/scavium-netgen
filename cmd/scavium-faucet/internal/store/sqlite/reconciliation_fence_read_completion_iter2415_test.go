package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// Iter2415: an otherwise successful SQLite lease read is not authorization
// when its published expiry was crossed before returning to the caller.
// Use a fixed clock to test the boundary without scheduler-dependent sleeps.
func TestFence2415ReadCompletionRejectsExpiryAndCancellation(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	token := ReconciliationFence{Owner: "fence-2415", Generation: 1, ExpiresAt: now.Add(time.Nanosecond)}
	if err := validateFenceReadCompletion2415(context.Background(), token, now); err != nil {
		t.Fatalf("live token: %v", err)
	}
	for _, expiry := range []time.Time{now, now.Add(-time.Nanosecond), {}} {
		token.ExpiresAt = expiry
		if err := validateFenceReadCompletion2415(context.Background(), token, now); err == nil || !strings.Contains(err.Error(), "expired") {
			t.Fatalf("expiry %v accepted: %v", expiry, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	token.ExpiresAt = now.Add(time.Hour)
	if err := validateFenceReadCompletion2415(ctx, token, now); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if err := validateFenceReadCompletion2415(nil, token, now); err == nil {
		t.Fatal("nil context accepted")
	}
}
