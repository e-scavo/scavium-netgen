package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3129: a queue returning a lease whose retry deadline is still in
// the future cannot authorize a payout, even when its other fields are valid.
func TestWorker3129FutureRetryDeadlineFailsClosed(t *testing.T) {
	future := time.Now().Add(24 * time.Hour)
	bad := fakeClaim("future-retry-3129")
	bad.NextAttemptAt = &future
	safe := fakeClaim("safe-retry-3129")
	for _, withError := range []bool{false, true} {
		var adapterErr error
		if withError {
			adapterErr = errors.New("adapter failure")
		}
		q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, safe}, err: adapterErr}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || !strings.Contains(err.Error(), "reconciliation required") || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 1 || q.released[0] != safe.ID {
			t.Fatalf("future retry sent/released: err=%v calls=%d ack=%v release=%v", err, sender.calls, q.acked, q.released)
		}
	}
	q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad}}
	sender := &fakeSender{}
	if err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background()); err == nil || sender.calls != 0 || len(q.released) != 0 || len(q.acked) != 0 {
		t.Fatalf("single future retry sent/released: err=%v calls=%d ack=%v release=%v", err, sender.calls, q.acked, q.released)
	}
	past := time.Now().Add(-time.Minute)
	bad.NextAttemptAt = &past
	if !validUnsentReservation2652(bad) {
		t.Fatal("expired retry deadline rejected")
	}
	bad.NextAttemptAt = nil
	if !validUnsentReservation2652(bad) {
		t.Fatal("legacy absent retry deadline rejected")
	}
}
