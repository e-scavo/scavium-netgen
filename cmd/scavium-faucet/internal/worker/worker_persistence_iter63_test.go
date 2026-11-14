package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type persistenceErrorQueue struct {
	fakeQueue
	ackErr  error
	failErr error
}

func (q *persistenceErrorQueue) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	if q.ackErr != nil {
		return q.ackErr
	}
	return q.fakeQueue.Ack(ctx, id, tx)
}
func (q *persistenceErrorQueue) Fail(ctx context.Context, id, reason string, max int) error {
	if q.failErr != nil {
		return q.failErr
	}
	return q.fakeQueue.Fail(ctx, id, reason, max)
}

func TestWorkerReportsAckPersistenceFailure(t *testing.T) {
	q := &persistenceErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("ack-error")}}, ackErr: errors.New("database unavailable")}
	w := New(q, &fakeSender{}, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "persist acknowledgement") {
		t.Fatalf("expected ack persistence error, got %v", err)
	}
	if len(q.acked) != 0 {
		t.Fatal("failed ack must not be recorded")
	}
}
func TestWorkerReportsFailPersistenceFailure(t *testing.T) {
	q := &persistenceErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("fail-error")}}, failErr: errors.New("database unavailable")}
	w := New(q, &fakeSender{err: errors.New("rpc failure")}, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "persist failure") {
		t.Fatalf("expected failure persistence error, got %v", err)
	}
	if len(q.failed) != 0 {
		t.Fatal("failed transition must not be recorded")
	}
}
func TestWorkerStopsBeforeSendOnCancelledContext(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("cancelled")}}
	sender := &fakeSender{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if sender.calls != 0 {
		t.Fatalf("sender called after cancellation: %d", sender.calls)
	}
}
