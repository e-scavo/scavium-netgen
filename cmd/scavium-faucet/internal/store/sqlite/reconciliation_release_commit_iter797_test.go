package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A lease which has expired cannot be released as if cleanup succeeded.
// A successor's generation and ownership must remain untouched.
func TestReconciliationFence797ExpiredReleaseCannotAffectSuccessor(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	old, err := s.AcquireReconciliationFence(ctx, "release-797-old", 60*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(85 * time.Millisecond)
	if err := s.ReleaseReconciliationFence(ctx, *old); err == nil {
		t.Fatal("expired release unexpectedly succeeded")
	}
	successor, err := s.AcquireReconciliationFence(ctx, "release-797-new", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= old.Generation {
		t.Fatal("generation failed to advance")
	}
	if err := s.ReleaseReconciliationFence(ctx, *old); err == nil {
		t.Fatal("old generation released successor")
	}
	if err := s.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}

func TestReconciliationFence797CancelledReleasePreservesOwnership(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(context.Background(), "release-797-cancel", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ReleaseReconciliationFence(ctx, *token); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled release: %v", err)
	}
	if _, err := s.AcquireReconciliationFence(context.Background(), "release-797-other", time.Second); err == nil {
		t.Fatal("cancelled release freed live owner")
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
