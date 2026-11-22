package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A cancelled operator cannot certify a lease by relying on a stale read.
func TestFence1849CancelledReadCannotCertifyOwnership(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(context.Background(), "read-1849", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.validateReconciliationFenceRead321(ctx, *token); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled preflight: %v", err)
	}
	if err := s.validateReconciliationFenceRead321(context.Background(), *token); err != nil {
		t.Fatalf("live preflight: %v", err)
	}
}
