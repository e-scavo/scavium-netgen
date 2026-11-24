package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter2167: renewal must not resurrect the authority of an expired caller
// token. The persisted lease may be alive because another goroutine renewed
// it, but the old token must stop authorizing guarded operations at its own
// deadline. The legacy pre-expiry release-after-renewal remains supported.
func TestFence2167ExpiredOldTokenCannotActAfterRenewal(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	original, err := s.AcquireReconciliationFence(ctx, "owner-2167", 120*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := s.RenewReconciliationFence(ctx, *original, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	wait := time.Until(original.ExpiresAt)
	if wait > 0 {
		time.Sleep(wait + 10*time.Millisecond)
	}
	if _, err := s.RenewReconciliationFence(ctx, *original, time.Minute); err == nil {
		t.Fatal("expired original token renewed live lease")
	}
	if err := s.ReleaseReconciliationFence(ctx, *original); err == nil {
		t.Fatal("expired original token released live lease")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *original); err == nil {
		t.Fatal("expired original token validated")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *renewed); err != nil {
		t.Fatalf("current renewed token rejected: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *renewed); err != nil {
		t.Fatalf("current renewed token cannot release: %v", err)
	}
}
