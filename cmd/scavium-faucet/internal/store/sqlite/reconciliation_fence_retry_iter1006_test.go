package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A canceled heartbeat must stop retrying SQLITE_BUSY without ever invoking
// another renewal after cancellation, even when the callback ignores context.
func TestFence1006CanceledBusyRetryStopsBeforeSecondAttempt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	err := retryBusyFenceRenewal790(ctx, func() error {
		attempts++
		cancel()
		return fenceBusy790{}
	})
	if !errors.Is(err, context.Canceled) || attempts != 1 {
		t.Fatalf("canceled heartbeat retried: attempts=%d err=%v", attempts, err)
	}
}

// A BUSY result cannot be treated as successful ownership, even when a
// deadline races the final callback. This is a retry-boundary safety contract.
func TestFence1006DeadlineAfterSuccessfulCallbackFailsClosed(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	attempts := 0
	err := retryBusyFenceRenewal790(ctx, func() error {
		attempts++
		<-ctx.Done()
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) || attempts != 1 {
		t.Fatalf("expired callback acknowledged: attempts=%d err=%v", attempts, err)
	}
}

// An ordinary non-BUSY failure is terminal; no retry may mask a lost fence.
func TestFence1006StaleErrorIsNotRetried(t *testing.T) {
	ctx := context.Background()
	stale := errors.New("stale reconciliation fence")
	attempts := 0
	err := retryBusyFenceRenewal790(ctx, func() error {
		attempts++
		return stale
	})
	if !errors.Is(err, stale) || attempts != 1 {
		t.Fatalf("stale lease retried: attempts=%d err=%v", attempts, err)
	}
}
