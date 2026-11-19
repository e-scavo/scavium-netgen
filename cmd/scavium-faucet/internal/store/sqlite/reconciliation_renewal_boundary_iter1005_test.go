package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// A busy writer may delay the heartbeat past the old lease expiry. Even when
// the writer subsequently becomes available, renewal must not revive it.
func TestFence1005BusyRetryCannotReviveExpiredLease(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "iter1005-expired", 300*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	attempts := 0
	retryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	err = retryBusyFenceRenewal790(retryCtx, func() error {
		attempts++
		if attempts == 1 {
			time.Sleep(350 * time.Millisecond)
			return fenceBusy790{}
		}
		_, e := s.RenewReconciliationFence(retryCtx, *token, time.Second)
		return e
	})
	if err == nil || !strings.Contains(err.Error(), "stale, expired or corrupt") {
		t.Fatalf("expired lease revived: attempts=%d err=%v", attempts, err)
	}
	if attempts != 2 {
		t.Fatalf("unexpected retries after stale fence: %d", attempts)
	}
	next, err := s.AcquireReconciliationFence(ctx, "iter1005-successor", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation <= token.Generation {
		t.Fatalf("generation not advanced: old=%d new=%d", token.Generation, next.Generation)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err == nil {
		t.Fatal("stale owner released successor fence")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *next); err != nil {
		t.Fatalf("successor lost ownership: %v", err)
	}
}
