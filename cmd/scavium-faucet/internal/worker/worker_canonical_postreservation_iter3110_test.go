package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3110: the reservation is a state mutation between the first
// canonical preflight and the network send. A failed post-reservation audit
// must preserve the durable reservation for reconciliation, not broadcast.
func TestWorker3110CanonicalAuditAfterReservationFailureStopsSend(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("post-audit-3110")}}}
	sender := &hashSender495{}
	sentinel := errors.New("canonical evidence changed after reservation")
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error {
		calls++
		if calls == 2 {
			return sentinel
		}
		return nil
	})
	err := w.processBatch(context.Background())
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected canonical failure, got %v", err)
	}
	if calls != 2 || q.attempts != 1 || sender.calls != 0 {
		t.Fatalf("audits=%d reservations=%d sends=%d", calls, q.attempts, sender.calls)
	}
}

func TestWorker3111CanonicalAuditAfterReservationCancellationStopsSend(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("post-cancel-3111")}}}
	sender := &hashSender495{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error {
		calls++
		if calls == 2 {
			cancel()
		}
		return nil
	})
	err := w.processBatch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if calls != 2 || q.attempts != 1 || sender.calls != 0 {
		t.Fatalf("audits=%d reservations=%d sends=%d", calls, q.attempts, sender.calls)
	}
}

func TestWorker3112CanonicalAuditAfterReservationSuccessAllowsSend(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("post-pass-3112")}}}
	sender := &hashSender495{}
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error { calls++; return nil })
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls < 2 || sender.calls != 1 {
		t.Fatalf("audits=%d sends=%d", calls, sender.calls)
	}
}

// Impl26/3113: a mixed recovery+canonical deployment must run both preflight
// checks before reserving and repeat both, in order, after the reservation.
// A canonical failure at that second boundary must not reach the sender.
func TestWorker3113RecoveryAndCanonicalAuditOrderedAcrossReservation(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("ordered-3113")}}}
	sender := &hashSender495{}
	order := []string{}
	sentinel := errors.New("canonical changed after reservation")
	w := New(q, sender, DefaultConfig(), nil).
		WithConfirmedRecovery422(func(context.Context) error {
			order = append(order, "recovery")
			return nil
		}).
		WithCanonicalAudit2944(func(context.Context) error {
			order = append(order, "audit")
			if q.attempts == 1 {
				return sentinel
			}
			return nil
		})
	err := w.processBatch(context.Background())
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected post-reservation failure: %v", err)
	}
	want := []string{"recovery", "audit", "recovery", "audit"}
	if len(order) != len(want) {
		t.Fatalf("order=%v want=%v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order=%v want=%v", order, want)
		}
	}
	if q.attempts != 1 || sender.calls != 0 {
		t.Fatalf("reservations=%d sends=%d", q.attempts, sender.calls)
	}
}
