package worker

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter2634: whitespace-only queue identities cannot be durably ACKed or
// reconciled; reject them before any external broadcast, without requeue.
func TestWorker2634WhitespaceIdentityNeverBroadcasts(t *testing.T) {
	for _, id := range []string{" ", "\t\n", "   \t "} {
		t.Run(strings.ReplaceAll(id, "\n", "newline"), func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{fakeClaim(id)}}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "invalid identity") {
				t.Fatalf("expected invalid identity, got %v", err)
			}
			if sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
				t.Fatalf("unsafe broadcast/persistence: calls=%d acked=%v failed=%v", sender.calls, q.acked, q.failed)
			}
		})
	}
}

// Iter2635: cancellation must not issue a storage release using a blank
// identifier, which could target an unrelated lease in a faulty adapter.
func TestWorker2635CanceledWhitespaceIdentityCannotRelease(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("  ")}}
	err := New(q, &fakeSender{}, DefaultConfig(), nil).releaseCanceledReservation(ctx, "  ", ctx.Err())
	if err == nil || !strings.Contains(err.Error(), "no claim ID") {
		t.Fatalf("expected blank release identity rejection, got %v", err)
	}
}
