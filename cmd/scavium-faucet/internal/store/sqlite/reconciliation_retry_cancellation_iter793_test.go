package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A successful callback cannot turn an expired operator deadline into a
// successful heartbeat. This also applies to cleanup release.
func TestRetryBusyFenceOperation793CancelDuringSuccessfulCallback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := retryBusyFenceOperation791(ctx, func() error {
		calls++
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestRetryBusyFenceOperation793DeadlineDuringSuccessfulCallback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	calls := 0
	err := retryBusyFenceOperation791(ctx, func() error {
		calls++
		<-ctx.Done()
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestRetryBusyFenceOperation793CancelDuringBusyCallback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := retryBusyFenceOperation791(ctx, func() error {
		calls++
		cancel()
		return fenceBusy790{}
	})
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestRetryBusyFenceOperation793NonBusyPreservesError(t *testing.T) {
	sentinel := errors.New("fence ownership lost")
	calls := 0
	err := retryBusyFenceOperation791(context.Background(), func() error {
		calls++
		return sentinel
	})
	if !errors.Is(err, sentinel) || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
