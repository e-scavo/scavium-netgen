package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type recoveryCancelQueue1555 struct {
	*fakeQueue
	cancel       context.CancelFunc
	fence        bool
	recovered    int
	dequeueCalls int
}

func (q *recoveryCancelQueue1555) RecoverReceivedClaims(context.Context, int) (int, error) {
	q.cancel()
	if q.fence {
		return 0, domain.ErrReconciliationFenceActive
	}
	return q.recovered, nil
}
func (q *recoveryCancelQueue1555) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.dequeueCalls++
	return q.fakeQueue.DequeueBatch(ctx, 1)
}
func TestIter1555CanceledRecoveryFenceMustNotReportHealthyDeferral(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &recoveryCancelQueue1555{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("fence-1555")}}, cancel: cancel, fence: true}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || q.dequeueCalls != 0 || sender.calls != 0 {
		t.Fatalf("canceled fence: err=%v dequeue=%d sends=%d", err, q.dequeueCalls, sender.calls)
	}
}
func TestIter1556CanceledSuccessfulRecoveryCannotReserve(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &recoveryCancelQueue1555{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("success-1556")}}, cancel: cancel, recovered: 1}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || q.dequeueCalls != 0 || sender.calls != 0 {
		t.Fatalf("canceled recovery: err=%v dequeue=%d sends=%d", err, q.dequeueCalls, sender.calls)
	}
}
