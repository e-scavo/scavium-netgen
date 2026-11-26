package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter2748: an adapter may commit Ack but lose the response. The worker must
// fail stop, not broadcast the next claim or retry the first in this batch.
type ackResponseLost2748 struct{ *fakeQueue }

func (q *ackResponseLost2748) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	if err := q.fakeQueue.Ack(ctx, id, tx); err != nil {
		return err
	}
	return errors.New("ack response lost after commit")
}
func TestWorker2748CommittedAckResponseLostStopsBatch(t *testing.T) {
	q := &ackResponseLost2748{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-2748"), fakeClaim("second-2748")}}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "persist acknowledgement") {
		t.Fatalf("expected uncertain ack response: %v", err)
	}
	if sender.calls != 1 || len(q.acked) != 1 || q.acked[0] != "first-2748" || len(q.failed) != 0 {
		t.Fatalf("unsafe retry: sends=%d acked=%v failed=%v", sender.calls, q.acked, q.failed)
	}
}
