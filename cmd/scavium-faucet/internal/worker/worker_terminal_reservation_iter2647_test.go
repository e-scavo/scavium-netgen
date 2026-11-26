package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2647: a faulty queue must not convert an already terminal/post-send
// snapshot into another payout. No Send, Ack, Fail, or automatic release is
// safe when the adapter's lifecycle disagrees with a fresh reservation.
func TestWorker2647TerminalReservationNeverBroadcasts(t *testing.T) {
	for _, status := range []domain.ClaimStatus{
		domain.ClaimStatusSent, domain.ClaimStatusConfirmed,
		domain.ClaimStatusFailed, domain.ClaimStatusRejected,
	} {
		t.Run(string(status), func(t *testing.T) {
			claim := fakeClaim("terminal-2647")
			claim.Status = status
			q := &fakeQueue{claims: []domain.Claim{claim}}
			s := &fakeSender{}
			err := New(q, s, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "reconciliation required") {
				t.Fatalf("expected fail-closed lifecycle rejection, got %v", err)
			}
			if s.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
				t.Fatalf("unsafe payout transition: sends=%d ack=%v fail=%v", s.calls, q.acked, q.failed)
			}
		})
	}
}

// Iter2648: cancellation can occur inside Dequeue after the lease was
// persisted. Terminal snapshots must remain reserved for reconciliation.
func TestWorker2648CanceledTerminalReservationNeverReleases(t *testing.T) {
	for _, status := range []domain.ClaimStatus{
		domain.ClaimStatusSent, domain.ClaimStatusConfirmed,
		domain.ClaimStatusFailed, domain.ClaimStatusRejected,
	} {
		t.Run(string(status), func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			claim := fakeClaim("cancel-terminal-2648")
			claim.Status = status
			q := &cancelSignedQueue2637{signedMalformedQueue2636: signedMalformedQueue2636{claimsReturned: []domain.Claim{claim}}, cancel: cancel}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
			if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "reconciliation required") {
				t.Fatalf("expected canceled protected reservation: %v", err)
			}
			if len(q.released) != 0 || sender.calls != 0 {
				t.Fatalf("unsafe release or send: released=%v sends=%d", q.released, sender.calls)
			}
		})
	}
}

// Iter2649: queued/sending legacy adapter snapshots must remain accepted;
// the lifecycle protection is deliberately limited to post-send/terminal.
func TestWorker2649ActiveReservationStatusCompatibility(t *testing.T) {
	for _, status := range []domain.ClaimStatus{domain.ClaimStatusQueued, domain.ClaimStatusSending} {
		t.Run(string(status), func(t *testing.T) {
			claim := fakeClaim("active-2649")
			claim.Status = status
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &fakeSender{}
			cfg := DefaultConfig()
			cfg.BatchSize = 1
			if err := New(q, sender, cfg, nil).processBatch(context.Background()); err != nil {
				t.Fatalf("unexpected lifecycle rejection: %v", err)
			}
			if sender.calls != 1 || len(q.acked) != 1 {
				t.Fatalf("expected single send/ack, got sends=%d ack=%v", sender.calls, q.acked)
			}
		})
	}
}
