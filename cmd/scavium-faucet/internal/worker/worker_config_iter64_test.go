package worker

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"
)

func TestWorkerRejectsInvalidConfigWithoutPolling(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		message string
	}{
		{"interval-zero", Config{BatchSize: 1, MaxRetries: 1}, "poll interval"},
		{"interval-negative", Config{BatchSize: 1, MaxRetries: 1, PollInterval: -time.Second}, "poll interval"},
		{"batch-zero", Config{MaxRetries: 1, PollInterval: time.Second}, "batch size"},
		{"retries-zero", Config{BatchSize: 1, PollInterval: time.Second}, "max retries"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("must-not-dequeue")}}
			sender := &fakeSender{}
			w := New(q, sender, tc.cfg, nil)
			for _, run := range []struct {
				name string
				fn   func() error
			}{
				{"run", func() error { return w.Run(context.Background()) }},
				{"batch", func() error { return w.processBatch(context.Background()) }},
			} {
				err := run.fn()
				if err == nil || !strings.Contains(err.Error(), tc.message) {
					t.Fatalf("%s: expected %s, got %v", run.name, tc.message, err)
				}
			}
			if sender.calls != 0 || len(q.claims) != 1 {
				t.Fatalf("invalid configuration dispatched work")
			}
		})
	}
}

type recoveryErrorQueue struct {
	fakeQueue
	called int
}

func (q *recoveryErrorQueue) RecoverReceivedClaims(_ context.Context, _ int) (int, error) {
	q.called++
	return 0, errors.New("recovery unavailable")
}
func TestWorkerRecoveryFailureStopsDequeue(t *testing.T) {
	q := &recoveryErrorQueue{fakeQueue: fakeQueue{claims: []domain.Claim{fakeClaim("reserved")}}}
	sender := &fakeSender{}
	w := New(q, sender, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "recovery unavailable") {
		t.Fatalf("expected recovery failure, got %v", err)
	}
	if q.called != 1 || len(q.claims) != 1 || sender.calls != 0 {
		t.Fatal("recovery failure must stop dequeue and send")
	}
}
