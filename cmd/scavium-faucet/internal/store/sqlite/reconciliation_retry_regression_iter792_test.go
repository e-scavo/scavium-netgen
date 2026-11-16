package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Regression: the shared retry helper must call the supplied operation,
// not an out-of-scope renewal closure. Both renewal and release use it.
func TestFenceRetry792OperationExecutedExactlyOnceOnSuccess(t *testing.T) {
	calls := 0
	err := retryBusyFenceOperation791(context.Background(), func() error {
		calls++
		return nil
	})
	if err != nil || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestFenceRetry792WrappedBusyRecoversAndDoesNotMaskPermanentError(t *testing.T) {
	permanent := errors.New("fence ownership lost")
	calls := 0
	err := retryBusyFenceOperation791(context.Background(), func() error {
		calls++
		if calls == 1 {
			return errors.Join(errors.New("sqlite write"), fenceBusy790{})
		}
		return permanent
	})
	if !errors.Is(err, permanent) || calls != 2 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestFenceRetry792ExpiredContextNeverInvokesOperation(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	calls := 0
	err := retryBusyFenceOperation791(ctx, func() error { calls++; return nil })
	if !errors.Is(err, context.DeadlineExceeded) || calls != 0 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestFenceRetry792PermanentBusyStopsAtBound(t *testing.T) {
	calls := 0
	err := retryBusyFenceOperation791(context.Background(), func() error {
		calls++
		return fenceBusy790{}
	})
	if !isSQLiteBusyReservation(err) || calls != 25 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
