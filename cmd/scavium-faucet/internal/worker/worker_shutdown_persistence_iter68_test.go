package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

type cancelDuringSend struct {
	cancel context.CancelFunc
	err    error
	calls  int
}

func (s *cancelDuringSend) Send(_ context.Context, _ domain.Claim) (domain.Transaction, error) {
	s.calls++
	s.cancel()
	if s.err != nil {
		return domain.Transaction{}, s.err
	}
	return domain.Transaction{Hash: common.HexToHash("0x1")}, nil
}

type contextCheckingQueue struct {
	fakeQueue
	ackContextOK, failContextOK bool
}

func (q *contextCheckingQueue) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	q.ackContextOK = ctx.Err() == nil
	if !q.ackContextOK {
		return ctx.Err()
	}
	return q.fakeQueue.Ack(ctx, id, tx)
}
func (q *contextCheckingQueue) Fail(ctx context.Context, id, reason string, retries int) error {
	q.failContextOK = ctx.Err() == nil
	if !q.failContextOK {
		return ctx.Err()
	}
	return q.fakeQueue.Fail(ctx, id, reason, retries)
}
func TestShutdownDuringSuccessfulSendStillPersistsAckIter68(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &contextCheckingQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("one"), fakeClaim("two")}}}
	sender := &cancelDuringSend{cancel: cancel}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation after persistence, got %v", err)
	}
	if !q.ackContextOK || len(q.acked) != 1 || q.acked[0] != "one" {
		t.Fatalf("ack not persisted after cancellation: %+v", q)
	}
	if sender.calls != 1 {
		t.Fatalf("unexpected extra sends: %d", sender.calls)
	}
}
func TestShutdownDuringFailedSendStillPersistsFailureIter68(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &contextCheckingQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("one"), fakeClaim("two")}}}
	sender := &cancelDuringSend{cancel: cancel, err: errors.New("rpc failure")}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if err == nil || !strings.Contains(err.Error(), "requires on-chain reconciliation") {
		t.Fatalf("uncertain send must remain reserved for reconciliation, got %v", err)
	}
	if len(q.failed) != 0 {
		t.Fatalf("uncertain send was incorrectly requeued: %+v", q)
	}
	if sender.calls != 1 {
		t.Fatalf("unexpected extra sends: %d", sender.calls)
	}
}
