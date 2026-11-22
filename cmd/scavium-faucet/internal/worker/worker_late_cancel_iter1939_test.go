package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type invalidRecoveryCount1939 struct {
	*fakeQueue
	cancel   context.CancelFunc
	count    int
	dequeues int
}

func (q *invalidRecoveryCount1939) RecoverReceivedClaims(context.Context, int) (int, error) {
	q.cancel()
	return q.count, nil
}
func (q *invalidRecoveryCount1939) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.dequeues++
	return q.fakeQueue.DequeueBatch(ctx, 1)
}
func TestIter1939InvalidRecoveryCountPreservesConcurrentShutdown(t *testing.T) {
	for _, count := range []int{-1, 2} {
		t.Run(strings.ReplaceAll(strings.TrimSpace(strings.Repeat("n", count+2)), " ", ""), func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			cfg := DefaultConfig()
			cfg.BatchSize = 1
			q := &invalidRecoveryCount1939{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("one")}}, cancel: cancel, count: count}
			sender := &fakeSender{}
			err := New(q, sender, cfg, nil).processBatch(ctx)
			if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "invalid count") || q.dequeues != 0 || sender.calls != 0 {
				t.Fatalf("err=%v dequeues=%d sends=%d", err, q.dequeues, sender.calls)
			}
		})
	}
}

type cancelDuringRelease1940 struct {
	*partialReservation1586
	cancel       context.CancelFunc
	releaseCause error
}

func (q *cancelDuringRelease1940) ReleaseUnsentClaim(ctx context.Context, id string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	q.released = append(q.released, id)
	q.cancel()
	return q.releaseCause
}
func TestIter1940ReservationAdapterErrorAndLateCleanupCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	adapterErr := errors.New("lease adapter failed")
	q := &cancelDuringRelease1940{partialReservation1586: &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{fakeClaim("reserved")}, err: adapterErr}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, adapterErr) || !errors.Is(err, context.Canceled) || len(q.released) != 1 || sender.calls != 0 {
		t.Fatalf("err=%v releases=%v sends=%d", err, q.released, sender.calls)
	}
}
func TestIter1941MalformedReservationLateCancellationAndCleanupFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cleanupErr := errors.New("release transaction failed")
	q := &cancelDuringRelease1940{partialReservation1586: &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{fakeClaim("one"), fakeClaim("two")}}, cancel: cancel, releaseCause: cleanupErr}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, cleanupErr) || !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "single reservation") || len(q.released) != 2 || sender.calls != 0 {
		t.Fatalf("err=%v releases=%v sends=%d", err, q.released, sender.calls)
	}
}
