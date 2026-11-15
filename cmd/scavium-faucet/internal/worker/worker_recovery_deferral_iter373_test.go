package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type recoveryFenceQueue373 struct {
	*fakeQueue
	blocked       bool
	recoveryCalls int
	dequeueCalls  int
	failure       error
}

func (q *recoveryFenceQueue373) RecoverReceivedClaims(context.Context, int) (int, error) {
	q.recoveryCalls++
	if q.failure != nil {
		return 0, q.failure
	}
	if q.blocked {
		return 0, domain.ErrReconciliationFenceActive
	}
	return 0, nil
}
func (q *recoveryFenceQueue373) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.dequeueCalls++
	return q.fakeQueue.DequeueBatch(ctx, 1)
}

func TestWorker373DefersRecoveryFenceThenResumes(t *testing.T) {
	q := &recoveryFenceQueue373{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("recovery-373")}}, blocked: true}
	sender := &fakeSender{}
	w := New(q, sender, DefaultConfig(), nil)
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if q.recoveryCalls != 1 || q.dequeueCalls != 0 || sender.calls != 0 || len(q.claims) != 1 {
		t.Fatal("recovery contention must not dequeue or send")
	}
	q.blocked = false
	if err := w.processBatch(context.Background()); err != nil {
		t.Fatal(err)
	}
	if q.recoveryCalls != 2 || q.dequeueCalls == 0 || sender.calls != 1 || len(q.acked) != 1 {
		t.Fatal("worker failed to resume after recovery lease release")
	}
}

func TestWorker374RecoveryCorruptionRemainsFatal(t *testing.T) {
	fatal := errors.New("corrupt reconciliation fence")
	q := &recoveryFenceQueue373{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("corrupt-374")}}, failure: fatal}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, fatal) || q.dequeueCalls != 0 || sender.calls != 0 || len(q.claims) != 1 {
		t.Fatalf("corruption must stop before dequeue: %v", err)
	}
}
