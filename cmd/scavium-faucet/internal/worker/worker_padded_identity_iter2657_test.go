package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter2657: SQLite's signed journal rejects padded claim IDs. The worker must
// enforce the same durable identity before Send, not only reject blank IDs.
func TestWorker2657PaddedClaimIDNeverBroadcasts(t *testing.T) {
	for _, id := range []string{" padded-2657", "padded-2657 ", "\tpadded-2657"} {
		claim := fakeClaim(id)
		q := &fakeQueue{claims: []domain.Claim{claim}}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || !strings.Contains(err.Error(), "unsafe reserved payout") || sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
			t.Fatalf("id=%q err=%v send=%d ack=%v fail=%v", id, err, sender.calls, q.acked, q.failed)
		}
	}
}

// Iter2658: cancellation after reservation cannot turn a padded durable ID
// into a release authorization. A different normalized ID could otherwise be
// targeted by an adapter that trims identifiers during release.
func TestWorker2658CanceledPaddedClaimIDPreservesReservation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	claim := fakeClaim(" padded-cancel-2658 ")
	q := &cancelSignedQueue2637{signedMalformedQueue2636: signedMalformedQueue2636{claimsReturned: []domain.Claim{claim}}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "reconciliation required") || len(q.released) != 0 || sender.calls != 0 || len(q.acked) != 0 {
		t.Fatalf("err=%v release=%v send=%d ack=%v", err, q.released, sender.calls, q.acked)
	}
}
