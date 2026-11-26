package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type cancelOnAck1929 struct {
	fakeQueue
	cancel context.CancelFunc
}

func (q *cancelOnAck1929) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	if err := q.fakeQueue.Ack(ctx, id, tx); err != nil {
		return err
	}
	q.cancel() // deterministic cancellation after durable acknowledgement
	return nil
}
func TestCanceledAfterLastAckDoesNotReturnSuccessIter1929(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &cancelOnAck1929{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("one"), fakeClaim("two")}}, cancel: cancel}
	s := &fakeSender{}
	cfg := DefaultConfig()
	cfg.BatchSize = 1
	err := New(q, s, cfg, nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after ack, got %v", err)
	}
	if len(q.acked) != 1 || q.acked[0] != "one" || s.calls != 1 {
		t.Fatalf("ack or send mismatch: ack=%v sends=%d", q.acked, s.calls)
	}
	if len(q.failed) != 0 {
		t.Fatalf("acknowledged payout requeued: %+v", q.failed)
	}
}

// Production recovery mode must preserve the signed transaction's durable Ack
// while propagating cancellation even for the last reservation of a batch.
func TestCanceledAfterLastAckWithConfirmedRecoveryIter1930(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &cancelOnAck1929{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("signed-one"), fakeClaim("signed-two")}}, cancel: cancel}
	sender := &hashSender495{}
	cfg := DefaultConfig()
	cfg.BatchSize = 1
	preflights := 0
	w := New(q, sender, cfg, nil).WithConfirmedRecovery422(func(context.Context) error { preflights++; return nil })
	err := w.processBatch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if preflights != 2 || sender.calls != 1 || len(q.acked) != 1 || q.acked[0] != "signed-one" {
		t.Fatalf("preflights=%d sends=%d ack=%v", preflights, sender.calls, q.acked)
	}
	if len(q.failed) != 0 {
		t.Fatalf("signed payout incorrectly requeued: %+v", q.failed)
	}
}
