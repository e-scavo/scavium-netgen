package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter479: a successful first payout must not inherit an earlier canonical
// preflight for the next payout in the same polling cycle.
func TestWorker479RecoveryFailureBetweenReservations(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-479"), fakeClaim("second-479")}}
	sender := &hashSender495{}
	calls := 0
	lost := errors.New("canonical receipt changed")
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 3 {
			return lost
		}
		return nil
	})
	err := w.processBatch(context.Background())
	if !errors.Is(err, lost) {
		t.Fatalf("expected lost preflight: %v", err)
	}
	if calls != 3 || sender.calls != 1 || len(q.acked) != 1 || len(q.claims) != 1 || q.claims[0].ID != "second-479" {
		t.Fatalf("next reservation was not blocked: preflights=%d sends=%d ack=%d remaining=%v", calls, sender.calls, len(q.acked), q.claims)
	}
}

func TestWorker479RecoveryRunsForEachReservation(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("a-479"), fakeClaim("b-479"), fakeClaim("c-479")}}
	sender := &hashSender495{}
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { calls++; return nil })
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sender.calls != 3 || len(q.acked) != 3 || calls != 7 {
		// Each reservation is revalidated before broadcast; the final preflight checks the empty queue slot.
		t.Fatalf("sends=%d ack=%d preflights=%d", sender.calls, len(q.acked), calls)
	}
}

func TestWorker479RecoveryCancellationBetweenReservations(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("a-479-cancel"), fakeClaim("b-479-cancel")}}
	sender := &hashSender495{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 3 {
			cancel()
		}
		return nil
	})
	if err := w.processBatch(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	if sender.calls != 1 || len(q.claims) != 1 {
		t.Fatalf("second payout after cancellation: sends=%d remaining=%d", sender.calls, len(q.claims))
	}
}
