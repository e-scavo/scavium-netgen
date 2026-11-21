package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

type dequeueCancelQueue1557 struct {
	*fakeQueue
	cancel context.CancelFunc
	fence  bool
	calls  int
}

func (q *dequeueCancelQueue1557) DequeueOneForPayout(context.Context) ([]domain.Claim, error) {
	q.calls++
	q.cancel()
	if q.fence {
		return nil, domain.ErrReconciliationFenceActive
	}
	return nil, nil
}
func TestIter1557CanceledReservationFenceNotHealthyDeferral(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &dequeueCancelQueue1557{fakeQueue: &fakeQueue{}, cancel: cancel, fence: true}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || q.calls != 1 || sender.calls != 0 {
		t.Fatalf("err=%v calls=%d sends=%d", err, q.calls, sender.calls)
	}
}
func TestIter1558CanceledEmptyReservationNotIdleBatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &dequeueCancelQueue1557{fakeQueue: &fakeQueue{}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || q.calls != 1 || sender.calls != 0 {
		t.Fatalf("err=%v calls=%d sends=%d", err, q.calls, sender.calls)
	}
}
