package sqlite

import (
	"context"
	"testing"
	"time"
)

// Two independent SQLite handles must never be able to transfer a live
// reconciliation lease, including after the original owner renews it.
func TestFence1007CrossHandleRenewalAndTransfer(t *testing.T) {
	path := testDatabasePath(t, "crosshandle-1007.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	token, err := first.AcquireReconciliationFence(ctx, "owner-a-1007", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := second.AcquireReconciliationFence(ctx, "owner-b-1007", 5*time.Second); err == nil {
		t.Fatal("second handle stole live lease")
	}
	renewed, err := second.RenewReconciliationFence(ctx, *token, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if renewed.Generation != token.Generation || !renewed.ExpiresAt.After(token.ExpiresAt) {
		t.Fatal("renewal changed generation or did not extend lease")
	}
	if err := first.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	successor, err := second.AcquireReconciliationFence(ctx, "owner-b-1007", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation <= token.Generation {
		t.Fatal("lease transfer did not advance generation")
	}
	if _, err := first.RenewReconciliationFence(ctx, *token, 10*time.Second); err == nil {
		t.Fatal("stale owner renewed successor")
	}
	if err := first.ReleaseReconciliationFence(ctx, *token); err == nil {
		t.Fatal("stale owner released successor")
	}
	if err := first.validateReconciliationFenceRead321(ctx, *successor); err != nil {
		t.Fatalf("successor ownership lost: %v", err)
	}
	if err := second.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
}

// Cancellation is not permission to alter ownership on another handle.
func TestFence1007CanceledCrossHandleCannotMutate(t *testing.T) {
	path := testDatabasePath(t, "cancel-1007.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	token, err := first.AcquireReconciliationFence(context.Background(), "owner-1007", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := second.RenewReconciliationFence(canceled, *token, 10*time.Second); err == nil {
		t.Fatal("canceled renewal accepted")
	}
	if err := second.ReleaseReconciliationFence(canceled, *token); err == nil {
		t.Fatal("canceled release accepted")
	}
	if err := second.validateReconciliationFenceRead321(context.Background(), *token); err != nil {
		t.Fatalf("live owner changed by canceled operations: %v", err)
	}
	if err := first.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
