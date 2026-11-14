package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

type cancelAfterReserveQueue struct {
	fakeQueue
	cancel     context.CancelFunc
	released   []string
	releaseErr error
}

func (q *cancelAfterReserveQueue) DequeueBatch(ctx context.Context, n int) ([]domain.Claim, error) {
	claims, err := q.fakeQueue.DequeueBatch(ctx, n)
	q.cancel()
	return claims, err
}
func (q *cancelAfterReserveQueue) ReleaseUnsentClaim(ctx context.Context, id string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	q.released = append(q.released, id)
	return q.releaseErr
}
func TestCancelAfterReservationReleasesWithoutSending(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("reserved")}}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if sender.calls != 0 {
		t.Fatalf("sent after cancellation: %d", sender.calls)
	}
	if len(q.released) != 1 || q.released[0] != "reserved" {
		t.Fatalf("release=%v", q.released)
	}
}
func TestCancelAfterReservationReleaseErrorIsVisible(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("reserved")}}, cancel: cancel, releaseErr: errors.New("database unavailable")}
	err := New(q, &fakeSender{}, DefaultConfig(), nil).processBatch(ctx)
	if err == nil || !strings.Contains(err.Error(), "database unavailable") {
		t.Fatalf("expected release error, got %v", err)
	}
}
