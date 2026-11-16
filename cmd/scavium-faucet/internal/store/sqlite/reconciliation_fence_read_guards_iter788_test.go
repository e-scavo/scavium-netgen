package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Iter788: the read-only preflight must fail closed for absent dependencies
// and malformed tokens without opening a transaction or touching a lease.
func TestReconciliationFenceReadGuards788(t *testing.T) {
	token := ReconciliationFence{Generation: 1, Owner: "operator-788"}
	var absent *Store
	for _, store := range []*Store{nil, absent, {}} {
		if err := store.validateReconciliationFenceRead321(context.Background(), token); err == nil {
			t.Fatal("read accepted absent store")
		}
	}
	store := openTempStore(t)
	defer store.Close()
	if err := store.validateReconciliationFenceRead321(nil, token); err == nil {
		t.Fatal("read accepted nil context")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store.validateReconciliationFenceRead321(ctx, token); !errors.Is(err, context.Canceled) {
		t.Fatalf("read cancelled context: %v", err)
	}
	for _, bad := range []ReconciliationFence{
		{}, {Generation: -1, Owner: "operator-788"},
		{Generation: 1, Owner: ""},
		{Generation: 1, Owner: " operator-788"},
		{Generation: 1, Owner: "operator-788 "},
	} {
		if err := store.validateReconciliationFenceRead321(context.Background(), bad); err == nil {
			t.Fatalf("read accepted invalid token %+v", bad)
		}
		if err := store.ReleaseReconciliationFence(context.Background(), bad); err == nil {
			t.Fatalf("release accepted invalid token %+v", bad)
		}
	}
	acquired, err := store.AcquireReconciliationFence(context.Background(), "operator-788", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.validateReconciliationFenceRead321(context.Background(), *acquired); err != nil {
		t.Fatalf("read rejected live token: %v", err)
	}
	if err := store.ReleaseReconciliationFence(context.Background(), *acquired); err != nil {
		t.Fatal(err)
	}
	if err := store.validateReconciliationFenceRead321(context.Background(), *acquired); err == nil {
		t.Fatal("read accepted released token")
	}
	next, err := store.AcquireReconciliationFence(context.Background(), "operator-788", time.Minute)
	if err != nil {
		t.Fatalf("invalid invocations damaged fence: %v", err)
	}
	if next.Generation <= acquired.Generation {
		t.Fatalf("generation did not advance: old=%d new=%d", acquired.Generation, next.Generation)
	}
	if err := store.validateReconciliationFenceRead321(context.Background(), *acquired); err == nil {
		t.Fatal("read accepted stale generation")
	}
	if err := store.ReleaseReconciliationFence(context.Background(), *next); err != nil {
		t.Fatal(err)
	}
}
