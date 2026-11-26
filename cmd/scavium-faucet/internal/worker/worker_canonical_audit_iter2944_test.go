package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWorker2944CanonicalAuditBeforePayout(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("audit-2944")}}}
	sender := &hashSender495{}
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error {
		calls++
		if sender.calls != 0 && calls == 1 {
			t.Fatal("audit after payout")
		}
		return nil
	})
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls == 0 || sender.calls != 1 {
		t.Fatalf("audit=%d payout=%d", calls, sender.calls)
	}
}
func TestWorker2944CanonicalAuditErrorBlocksPayout(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("blocked-2944")}}}
	sender := &hashSender495{}
	sentinel := errors.New("audit RPC failure")
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error { return sentinel })
	if err := w.processBatch(context.Background()); !errors.Is(err, sentinel) {
		t.Fatalf("error=%v", err)
	}
	if q.attempts != 0 || sender.calls != 0 {
		t.Fatal("audit failure reserved or sent payout")
	}
}
func TestWorker2944CanonicalAuditNilFailsClosed(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("nil-2944")}}}
	sender := &hashSender495{}
	if err := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(nil).processBatch(context.Background()); err == nil {
		t.Fatal("nil callback accepted")
	}
	if q.attempts != 0 || sender.calls != 0 {
		t.Fatal("nil callback changed payout")
	}
}
func TestWorker2944CanonicalAuditCancellationBlocksPayout(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("cancel-2944")}}}
	sender := &hashSender495{}
	ctx, cancel := context.WithCancel(context.Background())
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error { cancel(); return nil })
	if err := w.processBatch(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
	if q.attempts != 0 || sender.calls != 0 {
		t.Fatal("cancelled audit changed payout")
	}
}

// Iter2945: the confirmed recovery fence must precede canonical monitoring,
// and both must finish before the first payout reservation. Failure in the
// first preflight must not invoke the second one.
func TestWorker2945RecoveryThenCanonicalAuditOrder(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("ordered-2945")}}}
	sender := &hashSender495{}
	order := []string{}
	w := New(q, sender, DefaultConfig(), nil).
		WithConfirmedRecovery422(func(context.Context) error { order = append(order, "recovery"); return nil }).
		WithCanonicalAudit2944(func(context.Context) error {
			order = append(order, "audit")
			if len(order) == 2 && q.attempts != 0 {
				t.Fatal("reserved before initial preflight")
			}
			return nil
		})
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(order) < 2 || order[0] != "recovery" || order[1] != "audit" {
		t.Fatalf("order=%v", order)
	}
	if sender.calls != 1 {
		t.Fatalf("sends=%d", sender.calls)
	}
}
func TestWorker2945RecoveryFailureSkipsCanonicalAudit(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("skip-2945")}}}
	sender := &hashSender495{}
	auditCalls := 0
	sentinel := errors.New("recovery fence unavailable")
	w := New(q, sender, DefaultConfig(), nil).
		WithConfirmedRecovery422(func(context.Context) error { return sentinel }).
		WithCanonicalAudit2944(func(context.Context) error { auditCalls++; return nil })
	if err := w.processBatch(context.Background()); !errors.Is(err, sentinel) {
		t.Fatalf("error=%v", err)
	}
	if auditCalls != 0 || q.attempts != 0 || sender.calls != 0 {
		t.Fatal("recovery failure did not stop preflight")
	}
}

// Iter2969: a second payout must not inherit the first payout's canonical
// preflight. The second RPC inspection fails before any second reservation.
func TestWorker2969CanonicalAuditRepeatedBeforeNextReservation(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-2969"), fakeClaim("second-2969")}}}
	sender := &hashSender495{}
	auditCalls := 0
	sentinel := errors.New("canonical RPC unavailable on next reservation")
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error {
		auditCalls++
		if auditCalls == 2 {
			return sentinel
		}
		return nil
	})
	err := w.processBatch(context.Background())
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected second inspection failure, got %v", err)
	}
	if auditCalls != 2 || q.attempts != 1 || sender.calls != 1 {
		t.Fatalf("audit=%d reservations=%d sends=%d", auditCalls, q.attempts, sender.calls)
	}
}
