package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Iter2411: a proof reader must not turn a completed SQLite read into an
// authorization after cancellation or expiry at the commit boundary.
func TestProof2411CompletionRejectsCancelledOrExpiredAuthority(t *testing.T) {
	now := time.Now().UTC()
	live := ReconciliationFence{Owner: "proof-2411", Generation: 2411, ExpiresAt: now.Add(time.Minute)}
	if err := validateProofReadCompletion2411(context.Background(), live, now); err != nil {
		t.Fatalf("live proof rejected: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := validateProofReadCompletion2411(ctx, live, now); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled proof accepted: %v", err)
	}
	if err := validateProofReadCompletion2411(nil, live, now); err == nil {
		t.Fatal("nil context accepted")
	}
	for _, expiry := range []time.Time{now, now.Add(-time.Nanosecond)} {
		expired := live
		expired.ExpiresAt = expiry
		if err := validateProofReadCompletion2411(context.Background(), expired, now); err == nil {
			t.Fatalf("expired proof accepted: %v", expiry)
		}
	}
}
