package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3136: a retry scheduled before creation is not a credible durable
// reservation, even when its deadline is already in the past.
func TestWorker3136RetryBeforeCreationFailsClosed(t *testing.T) {
	for _, withError := range []bool{false, true} {
		created := time.Now().Add(-time.Hour)
		invalidRetry := created.Add(-time.Minute)
		bad := fakeClaim("invalid-retry-before-created-3136")
		bad.CreatedAt = created
		bad.UpdatedAt = created
		bad.NextAttemptAt = &invalidRetry
		good := fakeClaim("independent-valid-3136")
		var adapterErr error
		if withError {
			adapterErr = errors.New("queue returned partial error")
		}
		q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, good}, err: adapterErr}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || !strings.Contains(err.Error(), "reconciliation required") || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 1 || q.released[0] != good.ID {
			t.Fatalf("invalid retry reservation released or sent: err=%v calls=%d ack=%v released=%v", err, sender.calls, q.acked, q.released)
		}
	}
}

func TestWorker3137RetryCreationCompatibility(t *testing.T) {
	created := time.Now().Add(-2 * time.Hour)
	deadline := created.Add(time.Hour)
	claim := fakeClaim("compatible-retry-3137")
	claim.CreatedAt = created
	claim.UpdatedAt = created
	claim.NextAttemptAt = &deadline
	if !validUnsentReservation2652(claim) {
		t.Fatal("past retry after creation rejected")
	}
	claim.CreatedAt = time.Time{}
	if !validUnsentReservation2652(claim) {
		t.Fatal("legacy missing creation timestamp rejected")
	}
	claim.CreatedAt = created
	claim.NextAttemptAt = nil
	if !validUnsentReservation2652(claim) {
		t.Fatal("legacy absent retry timestamp rejected")
	}
}

// Impl26/3138: the normal single-claim path must also reject the inconsistent
// retry metadata without calling the broadcaster or releasing the durable ID.
func TestWorker3138SingleRetryBeforeCreationFailsClosed(t *testing.T) {
	created := time.Now().Add(-time.Hour)
	retry := created.Add(-time.Second)
	claim := fakeClaim("single-invalid-retry-3138")
	claim.CreatedAt = created
	claim.UpdatedAt = created
	claim.NextAttemptAt = &retry
	q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{claim}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 0 {
		t.Fatalf("single invalid retry sent/released: err=%v calls=%d ack=%v released=%v", err, sender.calls, q.acked, q.released)
	}
}
