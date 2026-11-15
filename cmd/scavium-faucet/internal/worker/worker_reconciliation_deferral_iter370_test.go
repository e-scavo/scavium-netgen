package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type fenceDeferralQueue370 struct {
	*fakeQueue
	blocked  bool
	attempts int
}

func (q *fenceDeferralQueue370) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.attempts++
	if q.blocked {
		return nil, domain.ErrReconciliationFenceActive
	}
	return q.fakeQueue.DequeueBatch(ctx, 1)
}

func TestWorker370DefersHealthyReconciliationFenceThenResumes(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("deferred-370")}}, blocked: true}
	sender := &fakeSender{}
	w := New(q, sender, DefaultConfig(), nil)
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatalf("healthy lease must defer poll: %v", err)
	}
	if q.attempts != 1 || sender.calls != 0 || len(q.claims) != 1 || len(q.acked) != 0 {
		t.Fatalf("claim changed during operator reconciliation: attempts=%d sends=%d queued=%d ack=%d", q.attempts, sender.calls, len(q.claims), len(q.acked))
	}
	q.blocked = false
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if sender.calls != 1 || len(q.acked) != 1 {
		t.Fatalf("worker did not resume: sends=%d ack=%d", sender.calls, len(q.acked))
	}
}

func TestWorker371DoesNotDeferCorruptFence(t *testing.T) {
	q := &fenceDeferralQueue370{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("corrupt-371")}}}
	// A corrupt fence is not the temporary contention sentinel.
	q.blocked = false
	fatal := errors.New("invalid reconciliation fence blocks payout reservation")
	wrapper := &fatalFenceQueue371{fenceDeferralQueue370: q, err: fatal}
	sender := &fakeSender{}
	err := New(wrapper, sender, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, fatal) || sender.calls != 0 || len(q.claims) != 1 {
		t.Fatalf("corruption must stop worker without sending: %v", err)
	}
}

type fatalFenceQueue371 struct {
	*fenceDeferralQueue370
	err error
}

func (q *fatalFenceQueue371) DequeueOneForPayout(context.Context) ([]domain.Claim, error) {
	return nil, q.err
}
