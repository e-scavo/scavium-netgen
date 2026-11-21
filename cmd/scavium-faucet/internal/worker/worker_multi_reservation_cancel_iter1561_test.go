package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type multiReserveCancel1561 struct {
	cancelAfterReserveQueue
}

func (q *multiReserveCancel1561) DequeueBatch(context.Context, int) ([]domain.Claim, error) {
	q.cancel()
	return q.claims, nil
}
func TestIter1561CanceledInvalidMultiReservationReleasesAll(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &multiReserveCancel1561{cancelAfterReserveQueue: cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, cancel: cancel}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "2 claims") || sender.calls != 0 || len(q.released) != 2 {
		t.Fatalf("err=%v sends=%d released=%v", err, sender.calls, q.released)
	}
}

func TestIter1562CanceledMultiReservationReportsCleanupFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &multiReserveCancel1561{cancelAfterReserveQueue: cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("first"), fakeClaim("second")}}, cancel: cancel, releaseErr: errors.New("release unavailable")}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "release unavailable") || sender.calls != 0 || len(q.released) != 2 {
		t.Fatalf("err=%v sends=%d released=%v", err, sender.calls, q.released)
	}
}
