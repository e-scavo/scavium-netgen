package sqlite

import (
	"context"
	"strconv"
	"testing"
	"time"
)

// Iter1070 exercises an actual process exit while owning a durable lease.
// The replacement process must not take over before expiry; once the expiry
// is reached it must advance generation and reject the dead owner's token.
func TestFence1070CrashedProcessTakeoverAndStaleToken(t *testing.T) {
	path := testDatabasePath(t, "crash-transfer-1070.db")
	cmd, stdin, reader := startFence795Child(t, path, "crash-long-914")
	generationRaw := readFence795Marker(t, reader, "FENCE795_READY:")
	generation, err := strconv.ParseInt(generationRaw, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("crash helper exited: %v", err)
	}
	_ = stdin.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if next, err := s.AcquireReconciliationFence(ctx, "replacement-1070", time.Minute); err == nil || next != nil {
		t.Fatalf("replaced crashed but unexpired owner: %+v %v", next, err)
	}
	// Simulate elapsed wall time without sleeping 12 seconds. This changes only
	// the lease deadline, not generation or ownership.
	expired := time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, expired); err != nil {
		t.Fatal(err)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "replacement-1070", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation != generation+1 {
		t.Fatalf("generation: child=%d successor=%d", generation, successor.Generation)
	}
	stale := ReconciliationFence{Generation: generation, Owner: "child-795"}
	if _, err := s.RenewReconciliationFence(ctx, stale, time.Minute); err == nil {
		t.Fatal("crashed owner renewed successor")
	}
	if err := s.ReleaseReconciliationFence(ctx, stale); err == nil {
		t.Fatal("crashed owner released successor")
	}
	if err := s.validateReconciliationFenceRead321(ctx, stale); err == nil {
		t.Fatal("crashed owner validated successor")
	}
	if err := s.validateReconciliationFenceRead321(ctx, *successor); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}
