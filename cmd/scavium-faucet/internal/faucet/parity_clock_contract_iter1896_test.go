package faucet

import (
	"context"
	"testing"
	"time"
)

// Iter1896: compare the two public adapters using the same production wall
// clock. The queue transition is owned by SQLite, so exact equality to the
// injected service clock would be an incorrect requirement; instead assert
// the timestamp lies inside the real transition window.
func TestParity1896WallClockQueueTransitionWindow(t *testing.T) {
	ctx := context.Background()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	store := openPersistentTestStore(t, "")
	defer store.Close()
	now := time.Now().UTC()
	disk := newPersistentTestService(t, store, cfg, now)
	mem := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	mem.SetClaimIDGenerator(func() (string, error) { return "parity-clock-1896", nil })
	request := ClaimRequest{Address: persistentTestAddress()}
	started := time.Now().UTC().Add(-time.Second)
	durable, err := disk.CreateClaim(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	ephemeral, err := mem.CreateClaim(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	diskTime, err := time.Parse(time.RFC3339Nano, durable.UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	memTime, err := time.Parse(time.RFC3339Nano, ephemeral.UpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	if diskTime.Before(started) || diskTime.After(time.Now().UTC().Add(time.Second)) {
		t.Fatalf("durable queue timestamp outside transition window: %v", diskTime)
	}
	if !memTime.Equal(now.Truncate(time.Second)) && !memTime.Equal(now) {
		t.Fatalf("memory adapter did not retain its injected clock: %v versus %v", memTime, now)
	}
	if durable.Status != ephemeral.Status || durable.AmountWei != ephemeral.AmountWei {
		t.Fatalf("public status/amount diverged: durable=%+v memory=%+v", durable, ephemeral)
	}
}
