package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3118: conflicting retry/creation snapshots for one durable ID
// cannot justify releasing a lease, even when amount and recipient match.
func TestWorker3118ConflictingRetryIdentityPreservesLease(t *testing.T) {
	base := fakeClaim("retry-3118")
	base.RetryCount = 1
	base.Reason = "first-attempt"
	base.CreatedAt = time.Unix(100, 0).UTC()
	base.UpdatedAt = time.Unix(150, 0).UTC()
	deadline := time.Unix(200, 0).UTC()
	base.NextAttemptAt = &deadline
	safe := fakeClaim("safe-3118")
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"retry_count", func(c *domain.Claim) { c.RetryCount++ }},
		{"retry_reason", func(c *domain.Claim) { c.Reason = "different" }},
		{"retry_deadline", func(c *domain.Claim) { changed := deadline.Add(time.Second); c.NextAttemptAt = &changed }},
		{"retry_deadline_missing", func(c *domain.Claim) { c.NextAttemptAt = nil }},
		{"created_at", func(c *domain.Claim) { c.CreatedAt = c.CreatedAt.Add(time.Second) }},
		{"updated_at", func(c *domain.Claim) { c.UpdatedAt = c.UpdatedAt.Add(time.Second) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := base
			tc.mutate(&changed)
			for _, reverse := range []bool{false, true} {
				for _, adapterError := range []bool{false, true} {
					claims := []domain.Claim{base, changed, safe}
					if reverse {
						claims[0], claims[1] = claims[1], claims[0]
					}
					var failure error
					if adapterError {
						failure = errors.New("adapter failed")
					}
					q := &signedMalformedQueue2636{claimsReturned: claims, err: failure}
					sender := &fakeSender{}
					err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
					if err == nil || !strings.Contains(err.Error(), "reconciliation required") {
						t.Fatalf("expected reconciliation, got %v", err)
					}
					if sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 1 || q.released[0] != safe.ID {
						t.Fatalf("unsafe send/ack/release: sends=%d ack=%v release=%v", sender.calls, q.acked, q.released)
					}
				}
			}
		})
	}
}

func TestWorker3119EqualRetryTimestampRepresentation(t *testing.T) {
	a := time.Unix(100, 0).UTC()
	b := a.In(time.FixedZone("offset", 3600))
	if !equalOptionalTime3118(nil, nil) || !equalOptionalTime3118(&a, &b) || equalOptionalTime3118(nil, &a) || equalOptionalTime3118(&a, nil) {
		t.Fatal("optional retry timestamp identity mismatch")
	}
}

// Impl26/3120: malformed negative retry counters must fail closed both in
// ordinary single-reservation send and in malformed multi-reservation cleanup.
func TestWorker3120NegativeRetryCounterFailsClosed(t *testing.T) {
	bad := fakeClaim("negative-retry-3120")
	bad.RetryCount = -1
	safe := fakeClaim("safe-retry-3120")
	for _, withError := range []bool{false, true} {
		var adapterErr error
		if withError {
			adapterErr = errors.New("queue failure")
		}
		q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, safe}, err: adapterErr}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 1 || q.released[0] != safe.ID {
			t.Fatalf("unsafe negative-retry cleanup: err=%v sends=%d ack=%v released=%v", err, sender.calls, q.acked, q.released)
		}
	}
	q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 0 {
		t.Fatalf("negative retry sent/released: err=%v sends=%d ack=%v released=%v", err, sender.calls, q.acked, q.released)
	}
}
