package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"
)

type cancelAndFailPersistence390 struct {
	fakeQueue
	cancel  context.CancelFunc
	ackErr  error
	failErr error
}

func (q *cancelAndFailPersistence390) Ack(_ context.Context, _ string, _ domain.Transaction) error {
	return q.ackErr
}
func (q *cancelAndFailPersistence390) Fail(_ context.Context, _, _ string, _ int) error {
	return q.failErr
}

// Cancellation during Send must not hide a failed durable acknowledgement.
func TestRun390ReportsAckFailureAfterShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &cancelAndFailPersistence390{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("ack390")}}, ackErr: errors.New("ack storage unavailable")}
	sender := &cancelDuringSend{cancel: cancel}
	cfg := DefaultConfig()
	cfg.PollInterval = time.Millisecond
	err := New(q, sender, cfg, nil).Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "ack storage unavailable") {
		t.Fatalf("shutdown hid ack failure: %v", err)
	}
	if sender.calls != 1 {
		t.Fatalf("send calls=%d", sender.calls)
	}
}

// Cancellation during an ambiguous send must preserve the reservation without a retry transition.
func TestRun391ReportsFailFailureAfterShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &cancelAndFailPersistence390{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("fail391")}}, failErr: errors.New("fail storage unavailable")}
	sender := &cancelDuringSend{cancel: cancel, err: errors.New("definitive rpc rejection")}
	cfg := DefaultConfig()
	cfg.PollInterval = time.Millisecond
	err := New(q, sender, cfg, nil).Run(ctx)
	if err == nil || !strings.Contains(err.Error(), "requires on-chain reconciliation") {
		t.Fatalf("shutdown must retain uncertain send for reconciliation: %v", err)
	}
	if len(q.failed) != 0 {
		t.Fatalf("ambiguous send was requeued after shutdown: %+v", q.failed)
	}
	if sender.calls != 1 {
		t.Fatalf("send calls=%d", sender.calls)
	}
}
