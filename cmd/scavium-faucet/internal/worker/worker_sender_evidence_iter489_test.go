package worker

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type senderWithEvidence489 struct {
	tx     domain.Transaction
	err    error
	cancel context.CancelFunc
	calls  int
}

func (s *senderWithEvidence489) Send(_ context.Context, _ domain.Claim) (domain.Transaction, error) {
	s.calls++
	if s.cancel != nil {
		s.cancel()
	}
	return s.tx, s.err
}

// A sender may return a hash and an ordinary RPC error. Never classify that
// as a definitive pre-broadcast failure: Fail would requeue the payout.
func TestWorker487HashOnErrorNeverFailsOrRequeues(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("hash-487"), fakeClaim("next-487")}}
	s := &senderWithEvidence489{tx: domain.Transaction{Hash: common.HexToHash("0x1234")}, err: errors.New("unclassified RPC failure")}
	w := New(q, s, DefaultConfig(), nil)
	if err := w.processBatch(context.Background()); err == nil {
		t.Fatal("expected reconciliation error")
	}
	if s.calls != 1 || len(q.failed) != 0 || len(q.acked) != 0 || len(q.claims) != 1 {
		t.Fatalf("unsafe retry: calls=%d failed=%d acked=%d queued=%d", s.calls, len(q.failed), len(q.acked), len(q.claims))
	}
}

// Cancellation during an in-flight sender call is not evidence that an
// ordinary returned error is safe to requeue, even if it is not typed.
func TestWorker488CancelledSendErrorNeverFailsOrRequeues(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("cancel-488"), fakeClaim("next-488")}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &senderWithEvidence489{err: errors.New("generic send failure"), cancel: cancel}
	w := New(q, s, DefaultConfig(), nil)
	if err := w.processBatch(ctx); err == nil {
		t.Fatal("expected reconciliation error")
	}
	if s.calls != 1 || len(q.failed) != 0 || len(q.acked) != 0 || len(q.claims) != 1 {
		t.Fatalf("unsafe retry: calls=%d failed=%d acked=%d queued=%d", s.calls, len(q.failed), len(q.acked), len(q.claims))
	}
}

func TestWorker489NilReceiverRecoveryBuilder(t *testing.T) {
	var w *Worker
	if got := w.WithConfirmedRecovery422(func(context.Context) error { return nil }); got != nil {
		t.Fatalf("nil worker builder returned %v", got)
	}
}
