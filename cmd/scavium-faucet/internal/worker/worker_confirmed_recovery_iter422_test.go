package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWorker422RecoveryOptInRunsBeforeReservation(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("recover-422")}}}
	sender := &hashSender495{}
	called := 0
	cfg := DefaultConfig()
	cfg.BatchSize = 1
	w := New(q, sender, cfg, nil).WithConfirmedRecovery422(func(ctx context.Context) error {
		called++
		if sender.calls != 0 || (called == 1 && q.attempts != 0) {
			t.Fatal("recovery must precede broadcast and initial reservation")
		}
		return nil
	})
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if called != 2 || sender.calls != 1 {
		t.Fatalf("recovery=%d sends=%d", called, sender.calls)
	}
}

func TestWorker422RecoveryFailurePreventsAnyBroadcast(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("blocked-422")}}}
	sender := &hashSender495{}
	lostFence := errors.New("lost reconciliation fence")
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { return lostFence })
	if err := w.processBatch(context.Background()); !errors.Is(err, lostFence) {
		t.Fatalf("expected recovery error, got %v", err)
	}
	if q.attempts != 0 || sender.calls != 0 || len(q.claims) != 1 {
		t.Fatal("recovery failure changed payout state")
	}
}

func TestWorker422RecoveryCancellationPreventsReservation(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("cancel-422")}}}
	sender := &hashSender495{}
	ctx, cancel := context.WithCancel(context.Background())
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { cancel(); return nil })
	if err := w.processBatch(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if q.attempts != 0 || sender.calls != 0 {
		t.Fatal("cancelled recovery must not reserve")
	}
}

func TestWorker422DefaultDoesNotInvokeRecovery(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("default-422")}}
	sender := &hashSender495{}
	if err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sender.calls != 1 {
		t.Fatal("default worker behavior changed")
	}
}

// An operator explicitly opting in with a nil callback must not silently
// disable the guard and allow payouts. The default (no opt-in) is unchanged.
func TestWorker422ExplicitNilRecoveryFailsClosed(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("nil-recovery-422")}}}
	sender := &hashSender495{}
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(nil)
	if err := w.processBatch(context.Background()); err == nil {
		t.Fatal("explicit nil recovery unexpectedly accepted")
	}
	if q.attempts != 0 || sender.calls != 0 || len(q.claims) != 1 {
		t.Fatal("explicit nil recovery modified payout state")
	}
}
