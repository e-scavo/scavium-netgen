package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The durable retry decision is already committed when shutdown arrives.
// Do not return a healthy poll or issue a second payout.
type cancelOnFail1931 struct {
	fakeQueue
	cancel  context.CancelFunc
	failErr error
}

func (q *cancelOnFail1931) Fail(ctx context.Context, id, reason string, retries int) error {
	if err := q.fakeQueue.Fail(ctx, id, reason, retries); err != nil {
		return err
	}
	q.cancel()
	return q.failErr
}
func TestCanceledAfterLastFailPreservesRetryIter1931(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &cancelOnFail1931{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("retry-one"), fakeClaim("retry-two")}}, cancel: cancel}
	sender := &fakeSender{err: errors.New("definite prebroadcast failure")}
	cfg := DefaultConfig()
	cfg.BatchSize = 1
	err := New(q, sender, cfg, nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if sender.calls != 1 || len(q.failed) != 1 || q.failed[0].claimID != "retry-one" || len(q.acked) != 0 {
		t.Fatalf("unexpected sends=%d fail=%v ack=%v", sender.calls, q.failed, q.acked)
	}
}
func TestCanceledAfterFailedFailPreservesBothErrorsIter1932(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	persistErr := errors.New("durable fail write rejected")
	q := &cancelOnFail1931{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("retry-one")}}, cancel: cancel, failErr: persistErr}
	sendErr := errors.New("sender failed before broadcast")
	sender := &fakeSender{err: sendErr}
	cfg := DefaultConfig()
	cfg.BatchSize = 1
	err := New(q, sender, cfg, nil).processBatch(ctx)
	if !errors.Is(err, persistErr) || !errors.Is(err, sendErr) || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected sender, persistence and cancellation causes, got %v", err)
	}
	if sender.calls != 1 || len(q.failed) != 1 || len(q.acked) != 0 {
		t.Fatalf("unexpected sends=%d failed=%v ack=%v", sender.calls, q.failed, q.acked)
	}
}
