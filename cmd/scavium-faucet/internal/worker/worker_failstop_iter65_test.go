package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A persistence failure leaves the on-chain outcome or retry bookkeeping
// uncertain. Stop the batch instead of initiating additional payouts.
func TestWorkerStopsBatchOnAckPersistenceError(t *testing.T) {
	q := &persistenceErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, ackErr: errors.New("db down")}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "persist acknowledgement") {
		t.Fatalf("unexpected error: %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("sent %d claims, want 1", sender.calls)
	}
}

func TestWorkerStopsBatchOnFailPersistenceError(t *testing.T) {
	q := &persistenceErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, failErr: errors.New("db down")}
	sender := &fakeSender{err: errors.New("rpc down")}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "persist failure") {
		t.Fatalf("unexpected error: %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("sent %d claims, want 1", sender.calls)
	}
}

func TestWorkerRejectsMissingDependencies(t *testing.T) {
	cases := []struct {
		name   string
		queue  domain.QueueStore
		sender domain.Sender
	}{
		{"missing-queue", nil, &fakeSender{}},
		{"missing-sender", &fakeQueue{}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := New(tc.queue, tc.sender, DefaultConfig(), nil)
			if err := w.processBatch(context.Background()); err == nil {
				t.Fatal("expected missing dependency error")
			}
			if err := w.Run(context.Background()); err == nil {
				t.Fatal("expected missing dependency error from Run")
			}
		})
	}
}
