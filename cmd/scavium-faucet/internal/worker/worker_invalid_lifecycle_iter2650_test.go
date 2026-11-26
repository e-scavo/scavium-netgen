package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2650: an adapter may return a syntactically valid claim whose lifecycle
// cannot represent an active payout reservation. Never authorize broadcast.
func TestWorker2650InvalidReservationLifecycleFailsClosed(t *testing.T) {
	for _, status := range []domain.ClaimStatus{"", "future-status", domain.ClaimStatusReceived, domain.ClaimStatusValidated, domain.ClaimStatusPaused} {
		t.Run(string(status), func(t *testing.T) {
			c := fakeClaim("invalid2650")
			c.Status = status
			q := &fakeQueue{claims: []domain.Claim{c}}
			s := &fakeSender{}
			err := New(q, s, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "reconciliation required") {
				t.Fatalf("expected reconciliation: %v", err)
			}
			if s.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
				t.Fatalf("unsafe transition: send=%d ack=%v fail=%v", s.calls, q.acked, q.failed)
			}
		})
	}
}

// Iter2651: cancellation and malformed-batch cleanup must not release an ID
// for which any snapshot has a lifecycle incompatible with a payout lease.
func TestWorker2651InvalidLifecycleNeverReleased(t *testing.T) {
	for _, status := range []domain.ClaimStatus{"", "future-status", domain.ClaimStatusReceived, domain.ClaimStatusPaused} {
		t.Run(string(status), func(t *testing.T) {
			active := fakeClaim("ambiguous2651")
			invalid := active
			invalid.Status = status
			other := fakeClaim("safe2651")
			for _, withErr := range []bool{false, true} {
				q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{active, invalid, other}}
				if withErr {
					q.err = errors.New("adapter failure")
				}
				s := &fakeSender{}
				err := New(q, s, DefaultConfig(), nil).processBatch(context.Background())
				if err == nil {
					t.Fatal("expected malformed reservation error")
				}
				if len(q.released) != 1 || q.released[0] != other.ID || s.calls != 0 {
					t.Fatalf("released=%v send=%d", q.released, s.calls)
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			q := &cancelSignedQueue2637{signedMalformedQueue2636: signedMalformedQueue2636{claimsReturned: []domain.Claim{invalid}}, cancel: cancel}
			err := New(q, &fakeSender{}, DefaultConfig(), nil).processBatch(ctx)
			if !errors.Is(err, context.Canceled) || len(q.released) != 0 {
				t.Fatalf("cancellation released ambiguous ID: %v %v", err, q.released)
			}
		})
	}
}
