package sqlite

import (
	"context"
	"testing"
	"time"
)

// A competing SQLite connection must not take over a lease during repeated
// heartbeats, and must be able to acquire immediately after the final release.
func TestFence3761CrossHandleHeartbeatContentionAndTransfer(t *testing.T) {
	path := testDatabasePath(t, "crosshandle-3761.db")
	owner, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	competitor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer competitor.Close()
	ctx := context.Background()
	token, err := owner.AcquireReconciliationFence(ctx, "heartbeat-3761", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	originalGeneration := token.Generation
	for i := 0; i < 3; i++ {
		renewed, err := owner.RenewReconciliationFence(ctx, *token, 2*time.Second)
		if err != nil {
			t.Fatalf("heartbeat %d: %v", i, err)
		}
		if renewed.Generation != originalGeneration {
			t.Fatalf("heartbeat %d changed generation", i)
		}
		token = renewed
		if stolen, err := competitor.AcquireReconciliationFence(ctx, "competitor-3761", 2*time.Second); err == nil {
			_ = competitor.ReleaseReconciliationFence(ctx, *stolen)
			t.Fatalf("competitor acquired live heartbeat at iteration %d", i)
		}
		if err := competitor.validateReconciliationFenceRead321(ctx, *token); err != nil {
			t.Fatalf("heartbeat %d invalid on competing handle: %v", i, err)
		}
	}
	if err := owner.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	successor, err := competitor.AcquireReconciliationFence(ctx, "competitor-3761", 2*time.Second)
	if err != nil {
		t.Fatalf("release did not transfer ownership: %v", err)
	}
	if successor.Generation <= originalGeneration {
		t.Fatal("successor did not advance generation")
	}
	if _, err := owner.RenewReconciliationFence(ctx, *token, 2*time.Second); err == nil {
		t.Fatal("old generation renewed successor")
	}
	if err := competitor.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}
