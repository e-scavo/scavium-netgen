package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The queue records each reservation and preserves unreserved claims when
// persistence of the first payout result fails.
type reservationTrackingQueue struct {
	fakeQueue
	sizes   []int
	ackErr  error
	failErr error
}

func (q *reservationTrackingQueue) DequeueBatch(ctx context.Context, n int) ([]domain.Claim, error) {
	q.sizes = append(q.sizes, n)
	return q.fakeQueue.DequeueBatch(ctx, n)
}
func (q *reservationTrackingQueue) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	if q.ackErr != nil {
		return q.ackErr
	}
	return q.fakeQueue.Ack(ctx, id, tx)
}
func (q *reservationTrackingQueue) Fail(ctx context.Context, id, reason string, maxRetries int) error {
	if q.failErr != nil {
		return q.failErr
	}
	return q.fakeQueue.Fail(ctx, id, reason, maxRetries)
}

func TestWorkerReservesOneClaimAtATimeOnAckError(t *testing.T) {
	q := &reservationTrackingQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, ackErr: errors.New("storage unavailable")}
	s := &fakeSender{}
	if err := New(q, s, DefaultConfig(), nil).processBatch(context.Background()); err == nil {
		t.Fatal("expected ack error")
	}
	if s.calls != 1 || len(q.claims) != 1 {
		t.Fatalf("calls=%d unreserved=%d; want 1 each", s.calls, len(q.claims))
	}
	if len(q.sizes) != 1 || q.sizes[0] != 1 {
		t.Fatalf("reservation sizes: %v", q.sizes)
	}
	if q.claims[0].ID != "second" {
		t.Fatalf("unexpected unreserved claim: %s", q.claims[0].ID)
	}
}

func TestWorkerReservesOneClaimAtATimeOnFailError(t *testing.T) {
	q := &reservationTrackingQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, failErr: errors.New("storage unavailable")}
	s := &fakeSender{err: errors.New("send failed")}
	if err := New(q, s, DefaultConfig(), nil).processBatch(context.Background()); err == nil {
		t.Fatal("expected fail persistence error")
	}
	if s.calls != 1 || len(q.claims) != 1 {
		t.Fatalf("calls=%d unreserved=%d; want 1 each", s.calls, len(q.claims))
	}
	if len(q.sizes) != 1 || q.sizes[0] != 1 {
		t.Fatalf("reservation sizes: %v", q.sizes)
	}
}

func TestWorkerSingleReservationsHonorBatchLimit(t *testing.T) {
	q := &reservationTrackingQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("one"), fakeClaim("two"), fakeClaim("three")}}}
	s := &fakeSender{}
	cfg := DefaultConfig()
	cfg.BatchSize = 2
	if err := New(q, s, cfg, nil).processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s.calls != 2 || len(q.claims) != 1 {
		t.Fatalf("calls=%d remaining=%d", s.calls, len(q.claims))
	}
	if len(q.sizes) != 2 || q.sizes[0] != 1 || q.sizes[1] != 1 {
		t.Fatalf("reservation sizes: %v", q.sizes)
	}
}
