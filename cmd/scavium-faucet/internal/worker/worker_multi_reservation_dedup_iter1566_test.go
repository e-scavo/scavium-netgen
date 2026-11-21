package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter1566: a malformed adapter may return two references to one persisted
// lease. Releasing twice can turn successful cleanup into a false failure.
func TestIter1566DuplicateReservationIDsReleasedOnlyOnce(t *testing.T) {
	q := &multiReservation1563{cancelAfterReserveQueue: cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("same"), fakeClaim("same")}}}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "2 claims") || sender.calls != 0 || len(q.released) != 1 || q.released[0] != "same" {
		t.Fatalf("err=%v sends=%d released=%v", err, sender.calls, q.released)
	}
}

// Iter1567: one malformed empty ID must not prevent the cleanup of other
// identifiable leases. Preserve both the contract and cleanup diagnostics.
func TestIter1567EmptyReservationIDStillReleasesValidLease(t *testing.T) {
	q := &multiReservation1563{cancelAfterReserveQueue: cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim(""), fakeClaim("valid")}}}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no claim ID") || !strings.Contains(err.Error(), "2 claims") || sender.calls != 0 || len(q.released) != 1 || q.released[0] != "valid" {
		t.Fatalf("err=%v sends=%d released=%v", err, sender.calls, q.released)
	}
}

// Iter1568: cancellation and release failures remain separately discoverable
// even when a duplicate reservation is returned by the adapter.
func TestIter1568DuplicateCanceledLeasePreservesCleanupError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := &multiReserveCancel1561{cancelAfterReserveQueue: cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("same"), fakeClaim("same")}}, cancel: cancel, releaseErr: errors.New("cleanup unavailable")}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "cleanup unavailable") || sender.calls != 0 || len(q.released) != 1 {
		t.Fatalf("err=%v sends=%d released=%v", err, sender.calls, q.released)
	}
}
