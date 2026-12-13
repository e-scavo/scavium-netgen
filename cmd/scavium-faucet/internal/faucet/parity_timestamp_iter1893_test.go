package faucet

import (
	"context"
	"testing"
	"time"
)

// Iter1893: SQLite's received->queued transition is a durable queue event,
// not a read-service clock event. Never rewrite its timestamp merely to make
// a mock-clock history equal to the in-memory adapter: recovery and replay
// chronology depend on the actual time of the queue transition.
func TestParity1893DurableQueueTimestampContract(t *testing.T) {
	ctx := context.Background()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	fixed := persistentTestNow().UTC().Truncate(time.Second)
	addr := persistentTestAddress()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	svc := newPersistentTestService(t, store, cfg, fixed)
	before := time.Now().UTC().Add(-2 * time.Second)
	created, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	history, err := svc.AddressHistory(ctx, addr, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(history.Claims) != 1 || history.Claims[0].ID != created.ID {
		t.Fatalf("unexpected history: %+v", history)
	}
	updated, err := time.Parse(time.RFC3339, history.Claims[0].UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Before(before) || updated.After(time.Now().UTC().Add(2*time.Second)) {
		t.Fatalf("durable queue timestamp %s outside actual transition window; injected clock %s", updated, fixed)
	}
	if history.Claims[0].UpdatedAt != created.UpdatedAt {
		t.Fatalf("claim response/history disagree: %s vs %s", created.UpdatedAt, history.Claims[0].UpdatedAt)
	}
}
