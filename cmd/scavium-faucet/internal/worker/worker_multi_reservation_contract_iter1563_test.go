package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

type multiReservation1563 struct{ cancelAfterReserveQueue }

func (q *multiReservation1563) DequeueBatch(context.Context, int) ([]domain.Claim, error) {
	return q.claims, nil
}

func TestIter1563MultiReservationWithoutCancellationReleasesEveryLease(t *testing.T) {
	q := &multiReservation1563{cancelAfterReserveQueue: cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "2 claims") || sender.calls != 0 || len(q.released) != 2 || q.released[0] != "first" || q.released[1] != "second" {
		t.Fatalf("err=%v sends=%d released=%v", err, sender.calls, q.released)
	}
}
func TestIter1564MultiReservationCleanupFailureDoesNotSkipRemaining(t *testing.T) {
	q := &multiReservation1563{cancelAfterReserveQueue: cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, releaseErr: errors.New("disk unavailable")}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "disk unavailable") || !strings.Contains(err.Error(), "2 claims") || sender.calls != 0 || len(q.released) != 2 {
		t.Fatalf("err=%v sends=%d released=%v", err, sender.calls, q.released)
	}
}
func TestIter1565CanceledReleaseFailureRetainsCancellationIdentity(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first")}}, cancel: cancel, releaseErr: errors.New("disk unavailable")}
	err := New(q, &fakeSender{}, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "disk unavailable") {
		t.Fatalf("err=%v", err)
	}
}
