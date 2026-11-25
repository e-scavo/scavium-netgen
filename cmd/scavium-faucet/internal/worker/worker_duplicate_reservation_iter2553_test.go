package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// A queue adapter that replays a previously ACKed claim in the same poll
// must not trigger a second on-chain submission, even if the sender would
// return a different hash for each invocation.
func TestWorker2553RepeatedClaimIDStopsBeforeSecondSend(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("repeat2553"), fakeClaim("repeat2553")}}
	s := &fakeSender{}
	w := New(q, s, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "reserved twice") {
		t.Fatalf("expected duplicate reservation fence, got %v", err)
	}
	if s.calls != 1 {
		t.Fatalf("sender called %d times, expected one", s.calls)
	}
	if len(q.acked) != 1 || q.acked[0] != "repeat2553" || len(q.failed) != 0 {
		t.Fatalf("unsafe queue transitions: acked=%v failed=%v", q.acked, q.failed)
	}
}

// Even a pre-broadcast error that was durably marked for retry must not
// cause a second attempt for the same claim inside one poll. A later poll
// may retry under the queue's normal retry budget and recovery checks.
func TestWorker2554RepeatedFailedClaimStopsBeforeSecondAttempt(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("failed2554"), fakeClaim("failed2554")}}
	s := &fakeSender{err: errors.New("preflight rejected")}
	w := New(q, s, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "reserved twice") {
		t.Fatalf("expected repeated reservation fence, got %v", err)
	}
	if s.calls != 1 || len(q.acked) != 0 || len(q.failed) != 1 {
		t.Fatalf("unsafe retry: sends=%d acked=%v failed=%v", s.calls, q.acked, q.failed)
	}
}
