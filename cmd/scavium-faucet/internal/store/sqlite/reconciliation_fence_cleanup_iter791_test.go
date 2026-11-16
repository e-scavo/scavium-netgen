package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A permanently busy database must not leave an unbounded retry goroutine
// when a caller supplies a context without a deadline.
func TestFenceRetry791PermanentBusyBounded(t *testing.T) {
	calls := 0
	err := retryBusyFenceOperation791(context.Background(), func() error {
		calls++
		return fenceBusy790{}
	})
	if err == nil || !isSQLiteBusyReservation(err) || calls != 25 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestFenceRetry791RejectsNilInputs(t *testing.T) {
	for _, tc := range []struct {
		ctx context.Context
		fn  func() error
	}{
		{nil, func() error { return nil }},
		{context.Background(), nil},
	} {
		if err := retryBusyFenceOperation791(tc.ctx, tc.fn); err == nil {
			t.Fatal("expected fail-closed input rejection")
		}
	}
}

func TestFenceRetry791ReleaseAfterBusy(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "cleanup-791", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	attempts := 0
	err = retryBusyFenceOperation791(ctx, func() error {
		attempts++
		if attempts <= 2 {
			return fenceBusy790{}
		}
		return s.ReleaseReconciliationFence(ctx, *token)
	})
	if err != nil || attempts != 3 {
		t.Fatalf("attempts=%d err=%v", attempts, err)
	}
	next, err := s.AcquireReconciliationFence(ctx, "after-cleanup-791", time.Second)
	if err != nil {
		t.Fatalf("fence remained held: %v", err)
	}
	if next.Generation <= token.Generation {
		t.Fatalf("generation did not advance: old=%d new=%d", token.Generation, next.Generation)
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
}

func TestFenceRetry791ReleaseStaleNeverRetried(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "stale-791", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	calls := 0
	err = retryBusyFenceOperation791(ctx, func() error { calls++; return s.ReleaseReconciliationFence(ctx, *token) })
	if err == nil || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestFenceRetry791CancellationDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	err := retryBusyFenceOperation791(ctx, func() error { calls++; cancel(); return fenceBusy790{} })
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
