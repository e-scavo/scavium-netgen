package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

type cancelRecoveryError1934 struct {
	*fakeQueue
	cancel   context.CancelFunc
	cause    error
	dequeues int
}

func (q *cancelRecoveryError1934) RecoverReceivedClaims(context.Context, int) (int, error) {
	q.cancel()
	return 0, q.cause
}
func (q *cancelRecoveryError1934) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.dequeues++
	return q.fakeQueue.DequeueBatch(ctx, 1)
}
func TestIter1934RecoveryErrorAndCancellationPreserved(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cause := errors.New("recovery transaction failed")
	q := &cancelRecoveryError1934{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("claim")}}, cancel: cancel, cause: cause}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) || q.dequeues != 0 || sender.calls != 0 {
		t.Fatalf("err=%v dequeues=%d sends=%d", err, q.dequeues, sender.calls)
	}
}
func TestIter1935ReservationErrorAndCancellationPreserved(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cause := errors.New("reservation transaction failed")
	q := &partialReservation1586{fakeQueue: &fakeQueue{}, err: cause, onDequeue: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) || sender.calls != 0 {
		t.Fatalf("err=%v sends=%d", err, sender.calls)
	}
}
func TestIter1936PreflightErrorAndCancellationPreserved(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cause := errors.New("canonical journal unavailable")
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("claim")}}
	sender := &fakeSender{}
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error { cancel(); return cause })
	err := w.processBatch(ctx)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) || sender.calls != 0 {
		t.Fatalf("err=%v sends=%d", err, sender.calls)
	}
}

type recoveredOnce1937 struct {
	*fakeQueue
	recovered bool
	dequeues  int
}

func (q *recoveredOnce1937) RecoverReceivedClaims(context.Context, int) (int, error) {
	if !q.recovered {
		q.recovered = true
		return 1, nil
	}
	return 0, nil
}
func (q *recoveredOnce1937) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.dequeues++
	return q.fakeQueue.DequeueBatch(ctx, 1)
}
func TestIter1937PostRepairPreflightErrorPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cause := errors.New("journal changed after repair")
	q := &recoveredOnce1937{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("claim")}}}
	sender := &fakeSender{}
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 2 {
			cancel()
			return cause
		}
		return nil
	})
	err := w.processBatch(ctx)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) || calls != 2 || q.dequeues != 0 || sender.calls != 0 {
		t.Fatalf("err=%v preflights=%d dequeues=%d sends=%d", err, calls, q.dequeues, sender.calls)
	}
}
func TestIter1938SubsequentPreflightErrorPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cause := errors.New("journal changed after first payout")
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}
	sender := &hashSender495{}
	calls := 0
	cfg := DefaultConfig()
	cfg.BatchSize = 2
	w := New(q, sender, cfg, nil).WithConfirmedRecovery422(func(context.Context) error {
		calls++
		if calls == 2 {
			cancel()
			return cause
		}
		return nil
	})
	err := w.processBatch(ctx)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) || calls != 2 || sender.calls != 0 || len(q.acked) != 0 {
		t.Fatalf("err=%v preflights=%d sends=%d acks=%d", err, calls, sender.calls, len(q.acked))
	}
}
