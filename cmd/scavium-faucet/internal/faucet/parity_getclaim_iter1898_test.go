package faucet

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Iter1898: cancellation while waiting on the in-memory lock must not return
// either a successful found result or a successful missing result.
func TestParity1898InMemoryGetClaimCanceledWhileWaiting(t *testing.T) {
	cfg := persistentTestConfig()
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return persistentTestNow() })
	svc.mu.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, _, err := svc.GetClaim(ctx, "missing"); done <- err }()
	cancel()
	svc.mu.Unlock()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected canceled lookup, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("lookup did not return")
	}
}
