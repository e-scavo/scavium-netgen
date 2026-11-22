package sqlite

import (
	"context"
	"testing"
	"time"
)

// A lease which has been taken over must reject even an otherwise valid
// predecessor token across both read-only and transactional authorization.
func TestFence1850TakeoverRejectsPredecessorRead(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	old, err := s.AcquireReconciliationFence(ctx, "old-1850", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	next, err := s.AcquireReconciliationFence(ctx, "new-1850", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation != old.Generation+1 {
		t.Fatalf("unexpected generation: %d", next.Generation)
	}
	if err := s.validateReconciliationFenceRead321(ctx, *old); err == nil {
		t.Fatal("predecessor read passed after takeover")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *next); err != nil {
		t.Fatalf("successor rejected: %v", err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *old); err == nil {
		t.Fatal("predecessor released successor")
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatalf("successor release: %v", err)
	}
}
