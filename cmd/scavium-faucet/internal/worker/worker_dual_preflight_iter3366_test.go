package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3366-3368: two independent canonical safety gates must both be
// rechecked after a durable dequeue. A failure at either boundary leaves the
// reserved claim for reconciliation and never broadcasts or ACKs it.
func TestWorker3366DualPreflightPostReservationFailures(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		failRecovery, failAudit   bool
		recoveryCalls, auditCalls int
	}{
		{"recovery-after-reservation", true, false, 2, 1},
		{"audit-after-reservation", false, true, 2, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("dual-preflight-3366")}}
			sender := &fakeSender{}
			recoveryCalls, auditCalls := 0, 0
			w := New(q, sender, DefaultConfig(), nil).
				WithConfirmedRecovery422(func(context.Context) error {
					recoveryCalls++
					if tc.failRecovery && recoveryCalls == 2 {
						return errors.New("recovery changed after reservation")
					}
					return nil
				}).
				WithCanonicalAudit2944(func(context.Context) error {
					auditCalls++
					if tc.failAudit && auditCalls == 2 {
						return errors.New("audit changed after reservation")
					}
					return nil
				})
			err := w.processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "after reservation") {
				t.Fatalf("expected fail closed post-reservation: %v", err)
			}
			if recoveryCalls != tc.recoveryCalls || auditCalls != tc.auditCalls || sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
				t.Fatalf("unsafe outcome: recovery=%d audit=%d sends=%d ack=%v fail=%v", recoveryCalls, auditCalls, sender.calls, q.acked, q.failed)
			}
		})
	}
}

// Impl26/3367: after one durable ACK, a new canonical failure must stop the
// second reservation. The successful first payment must not be undone.
func TestWorker3367SecondReservationCanonicalGate(t *testing.T) {
	for _, gate := range []string{"recovery", "audit"} {
		t.Run(gate, func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-3367"), fakeClaim("second-3367")}}
			sender := &fakeSender{}
			recoveryCalls, auditCalls := 0, 0
			w := New(q, sender, DefaultConfig(), nil).
				WithConfirmedRecovery422(func(context.Context) error {
					recoveryCalls++
					if gate == "recovery" && recoveryCalls == 3 {
						return errors.New("recovery changed before next reservation")
					}
					return nil
				}).
				WithCanonicalAudit2944(func(context.Context) error {
					auditCalls++
					if gate == "audit" && auditCalls == 3 {
						return errors.New("audit changed before next reservation")
					}
					return nil
				})
			err := w.processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "before subsequent reservation") {
				t.Fatalf("expected fail closed before second reservation: %v", err)
			}
			if sender.calls != 1 || len(q.acked) != 1 || len(q.failed) != 0 || len(q.claims) != 1 || q.claims[0].ID != "second-3367" {
				t.Fatalf("unsafe second payout: sends=%d ack=%v fail=%v remaining=%v recovery=%d audit=%d", sender.calls, q.acked, q.failed, q.claims, recoveryCalls, auditCalls)
			}
		})
	}
}

// Impl26/3368: on the successful path both gates are invoked at initial
// preflight, after each reservation, and before each subsequent reservation.
// This guards against silently dropping a canonical check while optimizing
// the worker batch loop.
func TestWorker3368DualPreflightSuccessfulBatchSequence(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-3368"), fakeClaim("second-3368")}}
	sender := &fakeSender{}
	sequence := []string{}
	w := New(q, sender, DefaultConfig(), nil).
		WithConfirmedRecovery422(func(context.Context) error { sequence = append(sequence, "recovery"); return nil }).
		WithCanonicalAudit2944(func(context.Context) error { sequence = append(sequence, "audit"); return nil })
	cfg := DefaultConfig()
	cfg.BatchSize = 2
	w.cfg = cfg
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatalf("unexpected batch error: %v", err)
	}
	expected := []string{"recovery", "audit", "recovery", "audit", "recovery", "audit", "recovery", "audit"}
	if len(sequence) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, sequence)
	}
	for i := range expected {
		if sequence[i] != expected[i] {
			t.Fatalf("gate order at %d: expected %v, got %v", i, expected, sequence)
		}
	}
	if sender.calls != 2 || len(q.acked) != 2 || len(q.failed) != 0 {
		t.Fatalf("unexpected payouts: sends=%d ack=%v fail=%v", sender.calls, q.acked, q.failed)
	}
}
