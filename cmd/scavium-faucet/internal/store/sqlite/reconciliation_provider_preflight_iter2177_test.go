package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2177: invalid calls must not execute a caller-supplied authority
// callback, even if it panics or has side effects. The fence is consulted
// only after structural preflight and cancellation checks.
func TestFencedBatch2177DoesNotInvokeProviderOnInvalidInput(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	cases := []struct {
		name  string
		store *Store
		ctx   context.Context
		max   int
		want  string
	}{
		{"nil store", nil, context.Background(), 1, "sqlite store"},
		{"nil context", s, nil, 1, "context"},
		{"invalid bound", s, context.Background(), 0, "invalid fenced reconciliation batch input"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			_, err := tc.store.reconcileConfirmedSignedTransactionsWithToken2169(tc.ctx, nil, 1, func() ReconciliationFence { calls++; panic("provider called") }, tc.max)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q, got %v", tc.want, err)
			}
			if calls != 0 {
				t.Fatalf("provider called %d times", calls)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	_, err := s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, nil, 1, func() ReconciliationFence { calls++; panic("provider called") }, 1)
	if err == nil || calls != 0 {
		t.Fatalf("cancelled call: err=%v provider calls=%d", err, calls)
	}
}
