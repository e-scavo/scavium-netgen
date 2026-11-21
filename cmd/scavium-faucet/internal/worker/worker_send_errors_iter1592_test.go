package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1592: a failed durable Fail must not erase the original send error.
func TestIter1592FailPersistencePreservesBothErrors(t *testing.T) {
	sendErr := errors.New("rpc rejected payout")
	persistErr := errors.New("sqlite transaction failed")
	q := &persistenceErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("fail-both")}}, failErr: persistErr}
	err := New(q, &fakeSender{err: sendErr}, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, sendErr) || !errors.Is(err, persistErr) || len(q.failed) != 0 {
		t.Fatalf("both errors must survive and no failed transition may be claimed: %v", err)
	}
}

// Iter1593: a cancellation racing an unrelated RPC failure leaves the payout
// in sending for reconciliation, and both reasons must remain inspectable.
type cancelOnSend1593 struct {
	cancel context.CancelFunc
	cause  error
	calls  int
}

func (s *cancelOnSend1593) Send(_ context.Context, _ domain.Claim) (domain.Transaction, error) {
	s.calls++
	s.cancel()
	return domain.Transaction{}, s.cause
}
func TestIter1593SendErrorPreservesConcurrentCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cause := errors.New("rpc transport failure")
	sender := &cancelOnSend1593{cancel: cancel, cause: cause}
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("uncertain-send")}}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) || sender.calls != 1 || len(q.failed) != 0 || len(q.acked) != 0 {
		t.Fatalf("must preserve both causes without requeue/ack: err=%v sends=%d", err, sender.calls)
	}
}

// Iter1594: a send may have succeeded just as shutdown begins. If the
// acknowledgement also fails, neither cancellation nor the durable error
// can be dropped; the payout must not be retried automatically.
func TestIter1594AckFailurePreservesConcurrentCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ackErr := errors.New("ack database failure")
	q := &persistenceErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("ack-cancel")}}, ackErr: ackErr}
	sender := &cancelDuringSend{cancel: cancel}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, ackErr) || !errors.Is(err, context.Canceled) || sender.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 {
		t.Fatalf("ack failure and cancellation must both survive without retry: %v", err)
	}
}
