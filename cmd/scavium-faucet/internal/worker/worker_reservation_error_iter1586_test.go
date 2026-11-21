package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type partialReservation1586 struct {
	*fakeQueue
	claims     []domain.Claim
	err        error
	released   []string
	releaseErr error
	onDequeue  func()
}

func (q *partialReservation1586) DequeueOneForPayout(context.Context) ([]domain.Claim, error) {
	if q.onDequeue != nil {
		q.onDequeue()
	}
	return q.claims, q.err
}
func (q *partialReservation1586) ReleaseUnsentClaim(_ context.Context, id string) error {
	q.released = append(q.released, id)
	return q.releaseErr
}

func TestIter1586PartialReservationErrorReleasesAndNeverSends(t *testing.T) {
	cause := errors.New("database returned error after lease commit")
	q := &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{fakeClaim("one"), fakeClaim("two"), fakeClaim("one")}, err: cause}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, cause) || sender.calls != 0 || len(q.released) != 2 || q.released[0] != "one" || q.released[1] != "two" {
		t.Fatalf("err=%v sends=%d releases=%v", err, sender.calls, q.released)
	}
}
func TestIter1587PartialReservationFenceCannotBeTreatedAsDeferral(t *testing.T) {
	q := &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{fakeClaim("reserved")}, err: domain.ErrReconciliationFenceActive}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, domain.ErrReconciliationFenceActive) || sender.calls != 0 || len(q.released) != 1 {
		t.Fatalf("err=%v sends=%d releases=%v", err, sender.calls, q.released)
	}
}
func TestIter1588PartialReservationCleanupFailurePreserved(t *testing.T) {
	cause := errors.New("adapter error")
	cleanup := errors.New("cleanup failed")
	q := &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{fakeClaim("reserved")}, err: cause, releaseErr: cleanup}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, cause) || !errors.Is(err, cleanup) || sender.calls != 0 || !strings.Contains(err.Error(), "release unsent claim") {
		t.Fatalf("err=%v sends=%d", err, sender.calls)
	}
}

// Iter1589: an adapter may commit a reservation, then cancel its caller and
// return an unrelated storage error. The worker must release the lease using
// a fresh context and preserve both independent failure causes.
func TestIter1589PartialReservationPreservesConcurrentCancellation(t *testing.T) {
	cause := errors.New("storage error after reservation")
	ctx, cancel := context.WithCancel(context.Background())
	q := &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{fakeClaim("reserved")}, err: cause}
	q.onDequeue = cancel
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, cause) || !errors.Is(err, context.Canceled) || sender.calls != 0 || len(q.released) != 1 {
		t.Fatalf("err=%v sends=%d releases=%v", err, sender.calls, q.released)
	}
}

// Iter1590: an adapter can return a reserved record without a durable ID.
// Never send it or silently treat cleanup as successful: the operator needs
// the original adapter error and the explicit inability to release the lease.
func TestIter1590PartialReservationMissingIdentityFailsClosed(t *testing.T) {
	cause := errors.New("adapter returned partial result")
	q := &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{{}}, err: cause}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, cause) || !strings.Contains(err.Error(), "no claim ID") || sender.calls != 0 || len(q.released) != 0 {
		t.Fatalf("err=%v sends=%d releases=%v", err, sender.calls, q.released)
	}
}

// Iter1591: cleanup must attempt every distinct reservation even if the first
// release fails, and the result must preserve the storage and cleanup causes.
func TestIter1591PartialReservationReleasesRemainingAfterCleanupFailure(t *testing.T) {
	cause := errors.New("dequeue failed")
	cleanup := errors.New("release failed")
	q := &partialReservation1586{fakeQueue: &fakeQueue{}, claims: []domain.Claim{fakeClaim("a"), fakeClaim("b"), fakeClaim("a")}, err: cause, releaseErr: cleanup}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if !errors.Is(err, cause) || !errors.Is(err, cleanup) || sender.calls != 0 || len(q.released) != 2 || q.released[0] != "a" || q.released[1] != "b" {
		t.Fatalf("err=%v sends=%d releases=%v", err, sender.calls, q.released)
	}
}
