package worker

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3125: a corrupt durable revision is not authorization to send or
// recycle a lease. Test both normal single-reservation and malformed cleanup.
func TestWorker3125ReversedRevisionFailsClosed(t *testing.T) {
	bad := fakeClaim("reversed-revision-3125")
	bad.CreatedAt = time.Unix(200, 0).UTC()
	bad.UpdatedAt = time.Unix(100, 0).UTC()
	safe := fakeClaim("safe-revision-3125")
	for _, withError := range []bool{false, true} {
		var adapterErr error
		if withError {
			adapterErr = errors.New("adapter failure")
		}
		q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, safe}, err: adapterErr}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || !strings.Contains(err.Error(), "reconciliation required") || sender.calls != 0 || len(q.acked) != 0 || len(q.released) != 1 || q.released[0] != safe.ID {
			t.Fatalf("reversed revision released/sent: err=%v calls=%d ack=%v release=%v", err, sender.calls, q.acked, q.released)
		}
	}
	q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad}}
	sender := &fakeSender{}
	if err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background()); err == nil || sender.calls != 0 || len(q.released) != 0 || len(q.acked) != 0 {
		t.Fatalf("single reversed revision sent/released: err=%v calls=%d ack=%v release=%v", err, sender.calls, q.acked, q.released)
	}
}

// Impl26/3126: matching valid revisions remain compatible, including legacy
// zero-valued timestamps; a time-zone representation must not alter identity.
func TestWorker3126TemporalIdentityCompatibility(t *testing.T) {
	a := fakeClaim("temporal-3126")
	if !validUnsentReservation2652(a) {
		t.Fatal("legacy timestamps rejected")
	}
	a.CreatedAt = time.Unix(100, 0).UTC()
	a.UpdatedAt = a.CreatedAt
	if !validUnsentReservation2652(a) {
		t.Fatal("equal timestamps rejected")
	}
	b := a
	b.CreatedAt = a.CreatedAt.In(time.FixedZone("offset", 3600))
	b.UpdatedAt = a.UpdatedAt.In(time.FixedZone("offset", 3600))
	if len(signedReservationIDs2638([]domain.Claim{a, b})) != 0 {
		t.Fatal("equivalent instants treated as conflicting")
	}
	b.UpdatedAt = b.CreatedAt.Add(-time.Second)
	if validUnsentReservation2652(b) {
		t.Fatal("reversed revision accepted")
	}
}
