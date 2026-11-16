package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fenceBusy790 struct{}

func (fenceBusy790) Error() string { return "sqlite busy" }
func (fenceBusy790) Code() int     { return 5 }

// Busy retries must restart the operation; a successful later attempt is
// allowed only while the same heartbeat context remains live.
func TestRetryBusyFenceRenewal790Transient(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	attempts := 0
	err := retryBusyFenceRenewal790(ctx, func() error {
		attempts++
		if attempts < 3 {
			return fenceBusy790{}
		}
		return nil
	})
	if err != nil || attempts != 3 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}

func TestRetryBusyFenceRenewal790NonBusyFailsClosed(t *testing.T) {
	sentinel := errors.New("stale fence")
	attempts := 0
	err := retryBusyFenceRenewal790(context.Background(), func() error {
		attempts++
		return sentinel
	})
	if !errors.Is(err, sentinel) || attempts != 1 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}

func TestRetryBusyFenceRenewal790Deadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 65*time.Millisecond)
	defer cancel()
	attempts := 0
	err := retryBusyFenceRenewal790(ctx, func() error {
		attempts++
		return fenceBusy790{}
	})
	if !errors.Is(err, context.DeadlineExceeded) || attempts < 1 || attempts > 8 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}

func TestRetryBusyFenceRenewal790CancelledBeforeAttempt(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	attempts := 0
	err := retryBusyFenceRenewal790(ctx, func() error { attempts++; return nil })
	if !errors.Is(err, context.Canceled) || attempts != 0 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
}

// Integration-level retry: a transient busy response must not replace the
// generation or owner; the actual renewal still validates the live DB token.
func TestRetryBusyFenceRenewal790PreservesDatabaseFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "operator-790", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	attempts := 0
	err = retryBusyFenceRenewal790(ctx, func() error {
		attempts++
		if attempts == 1 {
			return fenceBusy790{}
		}
		_, e := s.RenewReconciliationFence(ctx, *token, 5*time.Second)
		return e
	})
	if err != nil || attempts != 2 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
	if err := s.validateReconciliationFenceRead321(ctx, *token); err != nil {
		t.Fatalf("lease lost: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}

type fenceCode790 int

func (c fenceCode790) Error() string { return "sqlite error" }
func (c fenceCode790) Code() int     { return int(c) }

func TestRetryBusyFenceRenewal790ExtendedBusyAndLocked(t *testing.T) {
	for _, tc := range []struct {
		code    int
		retries bool
	}{
		{261, true}, // SQLITE_BUSY_RECOVERY: low byte 5
		{517, true}, // SQLITE_BUSY_SNAPSHOT: low byte 5
		{6, false},  // SQLITE_LOCKED: not an explicitly retryable busy error
	} {
		calls := 0
		err := retryBusyFenceRenewal790(context.Background(), func() error {
			calls++
			if calls == 1 {
				return fenceCode790(tc.code)
			}
			return nil
		})
		if tc.retries && (err != nil || calls != 2) {
			t.Fatalf("code=%d calls=%d err=%v", tc.code, calls, err)
		}
		if !tc.retries && (err == nil || calls != 1) {
			t.Fatalf("code=%d calls=%d err=%v", tc.code, calls, err)
		}
	}
}
