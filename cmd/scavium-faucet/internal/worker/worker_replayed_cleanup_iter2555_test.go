package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

type replayCleanupQueue2555 struct {
	*fakeQueue
	calls    int
	mode     string
	released []string
	cancel   context.CancelFunc
}

func (q *replayCleanupQueue2555) DequeueOneForPayout(ctx context.Context) ([]domain.Claim, error) {
	q.calls++
	if q.calls == 1 {
		return []domain.Claim{fakeClaim("paid")}, nil
	}
	if q.mode == "error" {
		return []domain.Claim{fakeClaim("paid"), fakeClaim("fresh")}, errors.New("dequeue failed")
	}
	if q.mode == "cancel" {
		q.cancel()
		return []domain.Claim{fakeClaim("paid")}, nil
	}
	return []domain.Claim{fakeClaim("paid"), fakeClaim("fresh")}, nil
}
func (q *replayCleanupQueue2555) ReleaseUnsentClaim(_ context.Context, id string) error {
	q.released = append(q.released, id)
	return nil
}

func TestWorker2555NeverReleasesPriorACKDuringReplayCleanup(t *testing.T) {
	for _, mode := range []string{"error", "malformed", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			q := &replayCleanupQueue2555{fakeQueue: &fakeQueue{}, mode: mode, cancel: cancel}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
			if err == nil || !strings.Contains(err.Error(), "replayed") {
				t.Fatalf("missing replay fence: %v", err)
			}
			if sender.calls != 1 || len(q.acked) != 1 || q.acked[0] != "paid" {
				t.Fatalf("send/ack=%d/%v", sender.calls, q.acked)
			}
			for _, id := range q.released {
				if id == "paid" {
					t.Fatalf("released already ACKed payout: %v", q.released)
				}
			}
			if mode != "cancel" && (len(q.released) != 1 || q.released[0] != "fresh") {
				t.Fatalf("fresh reservation not released: %v", q.released)
			}
			if mode == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatalf("lost cancellation: %v", err)
			}
		})
	}
}
