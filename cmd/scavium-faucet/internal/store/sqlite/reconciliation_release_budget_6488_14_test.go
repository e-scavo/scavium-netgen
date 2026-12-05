package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestReleaseBudget6488_14RejectsExpiredAndStale(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	live, err := s.AcquireReconciliationFence(ctx, "cleanup-6488-14", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	stale := *live
	stale.Generation++
	if err := s.releaseReconciliationFenceBounded6488_14(stale); err == nil {
		t.Fatal("stale generation was allowed to release the live lease")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *live); err != nil {
		t.Fatalf("failed release disturbed live authority: %v", err)
	}
	expired := *live
	expired.ExpiresAt = time.Now().Add(-time.Second)
	if err := s.releaseReconciliationFenceBounded6488_14(expired); err == nil || !strings.Contains(err.Error(), "live fence") {
		t.Fatalf("expired token was accepted: %v", err)
	}
	if err := s.releaseReconciliationFenceBounded6488_14(*live); err != nil {
		t.Fatal(err)
	}
	next, err := s.AcquireReconciliationFence(ctx, "next-cleanup-6488-14", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation != live.Generation+1 {
		t.Fatalf("unexpected generation: %d", next.Generation)
	}
	if err := s.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
}

// The legacy five-second cleanup deadline would fail this case with SQLite
// writer contention, despite the 30-second fence still being valid.
func TestReleaseBudget6488_14SurvivesWriterBeyondFiveSeconds(t *testing.T) {
	if testing.Short() {
		t.Skip("focal extended SQLite writer contention")
	}
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	lease, err := s.AcquireReconciliationFence(ctx, "contended-cleanup-6488-14", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	writer, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	releasedWriter := make(chan error, 1)
	go func() {
		time.Sleep(5400 * time.Millisecond)
		_, e := writer.ExecContext(ctx, "ROLLBACK")
		releasedWriter <- e
	}()
	began := time.Now()
	releaseErr := s.releaseReconciliationFenceBounded6488_14(*lease)
	if err := <-releasedWriter; err != nil {
		t.Fatal(err)
	}
	if releaseErr != nil {
		t.Fatalf("live lease cleanup after contention: %v", releaseErr)
	}
	if d := time.Since(began); d < 5*time.Second {
		t.Fatalf("contention test did not cover legacy 5s deadline: %s", d)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "after-contention-6488-14", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation != lease.Generation+1 {
		t.Fatalf("generation was not preserved: %d", successor.Generation)
	}
	if err := s.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}

// Cleanup cannot wait out contention and then retroactively report a release
// of an expired lease. The durable owner is untouched until a new generation
// is acquired under normal SQLite authority rules.
func TestReleaseBudget6488_14FailsClosedWhenLeaseExpires(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	lease, err := s.AcquireReconciliationFence(ctx, "expiring-cleanup-6488-14", 650*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	writer, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		time.Sleep(1100 * time.Millisecond)
		_, e := writer.ExecContext(ctx, "ROLLBACK")
		done <- e
	}()
	if err := s.releaseReconciliationFenceBounded6488_14(*lease); err == nil {
		t.Fatal("cleanup of expired lease unexpectedly succeeded")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	var owner string
	if err := s.db.QueryRowContext(ctx, "SELECT owner FROM reconciliation_fence WHERE id=1").Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != lease.Owner {
		t.Fatalf("expired lease was incorrectly cleared: %q", owner)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "new-after-expiry-6488-14", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation != lease.Generation+1 {
		t.Fatalf("unexpected generation: %d", successor.Generation)
	}
	if err := s.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}
