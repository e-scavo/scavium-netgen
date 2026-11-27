package worker

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2974: a canonical preflight failure after a committed ACK must never
// release or retransmit that first claim, nor reserve the second claim.
func TestWorker2974CanonicalFailureAfterFirstACK(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-2974"), fakeClaim("second-2974")}}
	sender := &hashSender495{}
	unavailable := errors.New("canonical RPC unavailable after first ACK")
	calls := 0
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error {
		calls++
		if calls == 3 {
			return unavailable
		}
		return nil
	})
	err := w.processBatch(context.Background())
	if !errors.Is(err, unavailable) {
		t.Fatalf("expected fail-closed audit: %v", err)
	}
	if sender.calls != 1 || len(q.acked) != 1 || len(q.claims) != 1 || q.claims[0].ID != "second-2974" || len(q.failed) != 0 {
		t.Fatalf("unsafe post-ACK continuation: sends=%d ack=%d remaining=%v failed=%v calls=%d", sender.calls, len(q.acked), q.claims, q.failed, calls)
	}
}
