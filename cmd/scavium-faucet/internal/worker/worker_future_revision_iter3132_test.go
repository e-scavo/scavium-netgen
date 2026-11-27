package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3132: future-dated snapshots cannot authorize either payout or
// release, regardless of which timestamp is corrupt or whether the queue
// returns a partial batch together with an error.
func TestWorker3132FutureRevisionFailsClosed(t *testing.T) {
	for _, field := range []string{"created", "updated"} {
		for _, withError := range []bool{false, true} {
			t.Run(field+map[bool]string{true: "-error", false: "-batch"}[withError], func(t *testing.T) {
				bad := fakeClaim("future-revision-3132")
				future := time.Now().Add(24 * time.Hour)
				if field == "created" {
					bad.CreatedAt = future
				} else {
					bad.UpdatedAt = future
				}
				safe := fakeClaim("safe-future-3132")
				var adapterErr error
				if withError {
					adapterErr = errors.New("queue error")
				}
				q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, safe}, err: adapterErr}
				sender := &fakeSender{}
				err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
				if err == nil || !strings.Contains(err.Error(), "reconciliation required") || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 1 || q.released[0] != safe.ID {
					t.Fatalf("future revision released/sent: err=%v calls=%d ack=%v release=%v", err, sender.calls, q.acked, q.released)
				}
			})
		}
	}
}

func TestWorker3133FutureRevisionSingleAndCompatibility(t *testing.T) {
	for _, field := range []string{"created", "updated"} {
		bad := fakeClaim("future-single-3133")
		future := time.Now().Add(24 * time.Hour)
		if field == "created" {
			bad.CreatedAt = future
		} else {
			bad.UpdatedAt = future
		}
		q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad}}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 0 {
			t.Fatalf("single future revision: %v", err)
		}
	}
	valid := fakeClaim("past-3133")
	valid.CreatedAt = time.Now().Add(-2 * time.Hour)
	valid.UpdatedAt = time.Now().Add(-time.Hour)
	if !validUnsentReservation2652(valid) {
		t.Fatal("past revision rejected")
	}
	valid.CreatedAt = time.Time{}
	valid.UpdatedAt = time.Time{}
	if !validUnsentReservation2652(valid) {
		t.Fatal("legacy zero revision rejected")
	}
}
