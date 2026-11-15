package worker

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A sender's cancellation/timeout is not proof that the network rejected
// the signed transaction. Keep the reserved claim for hash-based inspection.
func TestSenderContextErrorsDoNotRequeue392(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"cancelled", context.Canceled},
		{"deadline", context.DeadlineExceeded},
		{"wrapped_deadline", fmt.Errorf("rpc timeout: %w", context.DeadlineExceeded)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("sending392")}}
			sender := &fakeSender{err: tc.err}
			cfg := DefaultConfig()
			cfg.BatchSize = 2
			err := New(q, sender, cfg, nil).processBatch(context.Background())
			if !errors.Is(err, tc.err) || !strings.Contains(err.Error(), "on-chain reconciliation") {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(q.failed) != 0 || len(q.acked) != 0 || sender.calls != 1 {
				t.Fatalf("unsafe retry: failed=%v acked=%v sends=%d", q.failed, q.acked, sender.calls)
			}
		})
	}
}

func TestSenderContextErrorsStopRun393(t *testing.T) {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		q := &fakeQueue{claims: []domain.Claim{fakeClaim("sending393")}}
		sender := &fakeSender{err: cause}
		cfg := DefaultConfig()
		cfg.PollInterval = time.Millisecond
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		err := New(q, sender, cfg, nil).Run(ctx)
		if !errors.Is(err, cause) || !strings.Contains(err.Error(), "on-chain reconciliation") {
			t.Fatalf("worker silently exited: %v", err)
		}
		if len(q.failed) != 0 || sender.calls != 1 {
			t.Fatalf("unexpected retry: %+v calls=%d", q.failed, sender.calls)
		}
	}
}

// Cancellation of the parent during a sender-returned context error must not
// turn an ambiguous broadcast into a clean shutdown.
func TestSenderCancellationDuringShutdownRemainsVisible394(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("sending394")}}
	sender := &cancelDuringSend{cancel: cancel, err: context.Canceled}
	cfg := DefaultConfig()
	cfg.PollInterval = time.Millisecond
	err := New(q, sender, cfg, nil).Run(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "on-chain reconciliation") {
		t.Fatalf("ambiguous send hidden: %v", err)
	}
	if len(q.failed) != 0 || len(q.acked) != 0 || sender.calls != 1 {
		t.Fatalf("unexpected state: %+v %+v %d", q.failed, q.acked, sender.calls)
	}
}
