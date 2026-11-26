package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter2653CanceledMalformedReservationPreservesAmbiguousLease(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	claim := fakeClaim("malformed-reserved")
	claim.AmountWei = nil
	q := &cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{claim}}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || sender.calls != 0 || len(q.released) != 0 || !strings.Contains(err.Error(), "reconciliation required") {
		t.Fatalf("err=%v sends=%d releases=%v", err, sender.calls, q.released)
	}
}

func TestIter1560CanceledReservationWithoutIdentityFailsClosed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	claim := fakeClaim("malformed-reserved")
	claim.ID = ""
	q := &cancelAfterReserveQueue{fakeQueue: fakeQueue{claims: []domain.Claim{claim}}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "no claim ID") || sender.calls != 0 || len(q.released) != 0 {
		t.Fatalf("err=%v sends=%d releases=%v", err, sender.calls, q.released)
	}
}
