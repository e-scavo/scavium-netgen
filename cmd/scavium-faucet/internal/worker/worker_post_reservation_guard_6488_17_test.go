package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWorker6488_17UsesPostReservationGateAndKeepsGeneralPreflight(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("worker-6488-17")}}
	sender := &hashSender495{}
	preflights, guarded := 0, 0
	w := New(q, sender, DefaultConfig(), nil).
		WithConfirmedRecovery422(func(context.Context) error { preflights++; return nil }).
		WithPostReservationGuard6488_17(func(_ context.Context, c domain.Claim) error {
			guarded++
			if c.ID != "worker-6488-17" {
				t.Fatal("guard saw wrong claim")
			}
			return nil
		})
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if guarded != 1 || preflights != 2 || sender.calls != 1 || len(q.acked) != 1 {
		t.Fatalf("guard=%d pre=%d sends=%d ack=%d", guarded, preflights, sender.calls, len(q.acked))
	}
}

func TestWorker6488_17GuardFailureNeverBroadcasts(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("blocked-6488-17")}}
	sender := &hashSender495{}
	denied := errors.New("durable journal changed after reservation")
	w := New(q, sender, DefaultConfig(), nil).
		WithConfirmedRecovery422(func(context.Context) error { return nil }).
		WithPostReservationGuard6488_17(func(context.Context, domain.Claim) error { return denied })
	err := w.processBatch(context.Background())
	if !errors.Is(err, denied) || !strings.Contains(err.Error(), "after reservation") || sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
		t.Fatalf("guard failure allowed send: err=%v sends=%d", err, sender.calls)
	}
}
