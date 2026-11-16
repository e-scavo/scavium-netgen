package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter454: malformed entrypoints must never reserve or send payouts.
func TestWorker454NilContextFailsClosed(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("nil-context-454")}}}
	sender := &fakeSender{}
	called := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { called++; return nil })
	for name, run := range map[string]func() error{
		"batch": func() error { return w.processBatch(nil) },
		"run":   func() error { return w.Run(nil) },
	} {
		t.Run(name, func(t *testing.T) {
			if err := run(); err == nil || !strings.Contains(err.Error(), "requires context") {
				t.Fatalf("expected context rejection, got %v", err)
			}
			if called != 0 || q.attempts != 0 || sender.calls != 0 || len(q.claims) != 1 {
				t.Fatal("invalid context changed payout state")
			}
		})
	}
}

// Iter455: even an uninitialized worker must fail closed rather than panic.
func TestWorker455NilReceiverFailsClosed(t *testing.T) {
	var w *Worker
	if err := w.processBatch(context.Background()); err == nil || !strings.Contains(err.Error(), "worker is required") {
		t.Fatalf("batch: %v", err)
	}
	if err := w.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "worker is required") {
		t.Fatalf("run: %v", err)
	}
}

// Iter456: a callback returning a cancellation must not reserve or broadcast.
func TestWorker456RecoveryCancelledFailsClosed(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("callback-cancel-456")}}}
	sender := &fakeSender{}
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { return context.Canceled })
	if err := w.processBatch(context.Background()); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected callback cancellation, got %v", err)
	}
	if q.attempts != 0 || sender.calls != 0 || len(q.claims) != 1 {
		t.Fatal("cancelled callback changed payout state")
	}
}
