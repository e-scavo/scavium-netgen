package sqlite

import (
	"context"
	"errors"
	"testing"
)

type lifecycleBusy5964 struct{}

func (lifecycleBusy5964) Error() string { return "sqlite snapshot busy" }
func (lifecycleBusy5964) Code() int     { return 517 } // SQLITE_BUSY_SNAPSHOT

func TestLifecycle5964BusyRetryReopensAttemptAndStopsOnCancellation(t *testing.T) {
	calls := 0
	err := retryBusyLifecycle5963(context.Background(), func() error {
		calls++
		if calls < 3 {
			return lifecycleBusy5964{}
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("retry calls=%d err=%v", calls, err)
	}

	sentinel := errors.New("permanent domain conflict")
	calls = 0
	err = retryBusyLifecycle5963(context.Background(), func() error {
		calls++
		return sentinel
	})
	if !errors.Is(err, sentinel) || calls != 1 {
		t.Fatalf("nonbusy calls=%d err=%v", calls, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	calls = 0
	err = retryBusyLifecycle5963(ctx, func() error {
		calls++
		cancel()
		return lifecycleBusy5964{}
	})
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("cancel calls=%d err=%v", calls, err)
	}

	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	calls = 0
	err = retryBusyLifecycle5963(ctx2, func() error { calls++; return nil })
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("pre-cancel calls=%d err=%v", calls, err)
	}
}
