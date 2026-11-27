package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3369: a lost response after a durable ACK cannot authorize the next
// payout even if both preflight gates have just reported healthy evidence.
func TestWorker3369LostAckWithDualCanonicalGates(t *testing.T) {
	for _, tc := range []struct {
		name       string
		verified   bool
		inspectErr error
	}{
		{"verified", true, nil}, {"not-yet-visible", false, nil}, {"inspection-error", false, errors.New("sqlite unavailable")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &inspectedLostAck2750{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-3369"), fakeClaim("second-3369")}}, verified: tc.verified, inspectErr: tc.inspectErr}
			s := &fakeSender{}
			recoveries, audits := 0, 0
			cfg := DefaultConfig()
			cfg.BatchSize = 2
			w := New(q, s, cfg, nil).WithConfirmedRecovery422(func(context.Context) error { recoveries++; return nil }).WithCanonicalAudit2944(func(context.Context) error { audits++; return nil })
			err := w.processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "persist acknowledgement") {
				t.Fatalf("lost ACK was not fail-closed: %v", err)
			}
			if s.calls != 1 || len(q.acked) != 1 || len(q.failed) != 0 || q.inspected != 1 || recoveries != 2 || audits != 2 || len(q.claims) != 1 {
				t.Fatalf("unsafe second send: sends=%d ack=%v fail=%v inspected=%d gates=%d/%d remaining=%d", s.calls, q.acked, q.failed, q.inspected, recoveries, audits, len(q.claims))
			}
		})
	}
}

// Impl26/3370: a canonical gate may fail before dequeue, in which case the
// worker must not reserve, send, ACK, or mark the queued claim as failed.
func TestWorker3370CanonicalInitialPreflightFailsClosed(t *testing.T) {
	for _, gate := range []string{"recovery", "audit"} {
		t.Run(gate, func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-3370")}}
			s := &fakeSender{}
			w := New(q, s, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
				if gate == "recovery" {
					return errors.New("signed journal unavailable")
				}
				return nil
			}).WithCanonicalAudit2944(func(context.Context) error {
				if gate == "audit" {
					return errors.New("canonical receipt changed")
				}
				return nil
			})
			if err := w.processBatch(context.Background()); err == nil {
				t.Fatal("expected gate failure")
			}
			if s.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
				t.Fatalf("preflight mutated queue: sends=%d ack=%v fail=%v remaining=%d", s.calls, q.acked, q.failed, len(q.claims))
			}
		})
	}
}

// Impl26/3371: explicit recovery mode must preserve an ambiguous sender
// error without calling Fail or advancing to the next payout.
func TestWorker3371AmbiguousSenderStopsBatchWithDualGates(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-3371"), fakeClaim("second-3371")}}
	s := &fakeSender{err: errors.New("RPC timeout after possible broadcast")}
	cfg := DefaultConfig()
	cfg.BatchSize = 2
	w := New(q, s, cfg, nil).WithConfirmedRecovery422(func(context.Context) error { return nil }).WithCanonicalAudit2944(func(context.Context) error { return nil })
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "requires on-chain reconciliation") {
		t.Fatalf("ambiguous RPC outcome not preserved: %v", err)
	}
	if s.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
		t.Fatalf("unsafe retry after ambiguous RPC: sends=%d ack=%v fail=%v remaining=%d", s.calls, q.acked, q.failed, len(q.claims))
	}
}
