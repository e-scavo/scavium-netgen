package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter460: a live reconciliation fence blocks even an idempotent enqueue.
func TestEnqueueFence460BlocksAndRecovers(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("enqueue-fence-460")
	c.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "enqueue-fence-460", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Enqueue(ctx, c.ID); err == nil {
		t.Fatal("enqueue crossed live reconciliation fence")
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil || got.Status != domain.ClaimStatusReceived {
		t.Fatalf("claim changed under fence: %+v %v", got, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if err := s.Enqueue(ctx, c.ID); err != nil {
		t.Fatalf("enqueue after release: %v", err)
	}
	if err := s.Enqueue(ctx, c.ID); err != nil {
		t.Fatalf("idempotent enqueue after release: %v", err)
	}
}

// Iter461: a fence also rejects an already queued idempotent request.
func TestEnqueueFence461IdempotentBlocked(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("enqueue-fence-461")
	c.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "enqueue-fence-461", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(ctx, *token)
	if err := s.Enqueue(ctx, c.ID); err == nil {
		t.Fatal("idempotent enqueue ignored fence")
	}
}

// Iter462: malformed callers cannot panic or mutate the queue.
func TestEnqueueFence462InvalidInputs(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var nilStore *Store
	if err := nilStore.Enqueue(context.Background(), "x"); err == nil || !strings.Contains(err.Error(), "sqlite store") {
		t.Fatalf("nil store: %v", err)
	}
	if err := s.Enqueue(nil, "x"); err == nil || !strings.Contains(err.Error(), "context") {
		t.Fatalf("nil context: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Enqueue(ctx, "x"); err == nil {
		t.Fatal("cancelled context accepted")
	}
}
