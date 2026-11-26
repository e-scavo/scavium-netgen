package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2642: a successful pre-dequeue check is not sufficient to authorize
// broadcast when a different process can update the canonical journal while
// Dequeue persists a reservation. The second check must fail closed.
func TestWorker2642RecoveryChangesDuringReservationNeverBroadcasts(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("post-reservation-2642")}}
	sender := &hashSender495{}
	changed := errors.New("canonical journal changed during reservation")
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 2 {
			return changed
		}
		return nil
	})
	err := w.processBatch(context.Background())
	if !errors.Is(err, changed) || !strings.Contains(err.Error(), "after reservation") {
		t.Fatalf("expected post-reservation fence: %v", err)
	}
	if calls != 2 || sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
		t.Fatalf("unsafe transition: checks=%d sends=%d ack=%v failed=%v", calls, sender.calls, q.acked, q.failed)
	}
}

func TestWorker2643RecoveryRechecksBeforeBroadcast(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("post-reservation-ok-2643")}}
	sender := &hashSender495{}
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { calls++; return nil })
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Initial preflight, post-reservation preflight, and the next-slot preflight.
	if calls != 3 || sender.calls != 1 || len(q.acked) != 1 {
		t.Fatalf("checks=%d sends=%d ack=%v", calls, sender.calls, q.acked)
	}
}

// Iter2644: a cancellation raised by the post-reservation canonical check
// must prevent broadcast even if the callback itself reports nil. The
// reservation is intentionally retained for durable recovery.
func TestWorker2644CancellationAtPostReservationCheckPreventsBroadcast(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("cancel-post-reservation-2644")}}
	sender := &hashSender495{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 2 {
			cancel()
		}
		return nil
	})
	err := w.processBatch(ctx)
	if !errors.Is(err, context.Canceled) || calls != 2 || sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
		t.Fatalf("unsafe cancellation: err=%v checks=%d sends=%d ack=%v failed=%v", err, calls, sender.calls, q.acked, q.failed)
	}
}
