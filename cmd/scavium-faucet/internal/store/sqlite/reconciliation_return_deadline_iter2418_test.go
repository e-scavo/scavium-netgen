package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter2418: final operator success must not be reported under a fence whose
// published expiry passed after the last successful SQLite read.
func TestRecovery2418CompletionRejectsExpiredPublishedDeadline(t *testing.T) {
	ctx := context.Background()
	token := ReconciliationFence{Owner: "completion-2418", Generation: 2418, ExpiresAt: time.Unix(2418, 0).UTC()}
	before := token.ExpiresAt.Add(-time.Nanosecond)
	at := token.ExpiresAt
	if err := validateFenceReadCompletion2415(ctx, token, before); err != nil {
		t.Fatalf("valid fence rejected immediately before deadline: %v", err)
	}
	if err := validateFenceReadCompletion2415(ctx, token, at); err == nil {
		t.Fatal("fence accepted at exact expiry")
	}
	if err := validateFenceReadCompletion2415(ctx, token, at.Add(time.Nanosecond)); err == nil {
		t.Fatal("fence accepted after expiry")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := validateFenceReadCompletion2415(cancelled, token, before); err == nil {
		t.Fatal("cancelled completion accepted")
	}
}

// Iter2419: no caller can turn a structurally absent fence into a positive
// completion result merely by supplying a deadline in the future.
func TestRecovery2419CompletionRejectsMalformedAuthority(t *testing.T) {
	now := time.Unix(2419, 0).UTC()
	valid := ReconciliationFence{Owner: "completion-2419", Generation: 2419, ExpiresAt: now.Add(time.Hour)}
	cases := []struct {
		name  string
		token ReconciliationFence
	}{
		{"missing generation", ReconciliationFence{Owner: valid.Owner, ExpiresAt: valid.ExpiresAt}},
		{"missing owner", ReconciliationFence{Generation: valid.Generation, ExpiresAt: valid.ExpiresAt}},
		{"zero expiry", ReconciliationFence{Owner: valid.Owner, Generation: valid.Generation}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateFenceReadCompletion2415(context.Background(), tc.token, now); err == nil {
				t.Fatal("invalid authority accepted")
			}
		})
	}
	if err := validateFenceReadCompletion2415(context.Background(), valid, now); err != nil {
		t.Fatalf("valid authority rejected: %v", err)
	}
}
