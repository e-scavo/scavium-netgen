package faucet

import (
	"context"
	"testing"
	"time"
)

// Iter1635: compare the same public cooldown contract across the two backends,
// rather than inferring parity from independently passing package tests. This
// is a narrow parity witness, not a certificate of all SQLite/in-memory paths.
func TestParity1635AddressCooldownAcrossBackends(t *testing.T) {
	ctx := context.Background()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600
	now := persistentTestNow()
	addr := persistentTestAddress()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	persistent := newPersistentTestService(t, store, cfg, now)
	memory := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	memory.SetClaimIDGenerator(func() (string, error) { return "claim_memory_1635", nil })
	if _, err := persistent.CreateClaim(ctx, ClaimRequest{Address: addr}); err != nil {
		t.Fatalf("sqlite create: %v", err)
	}
	if _, err := memory.CreateClaim(ctx, ClaimRequest{Address: addr}); err != nil {
		t.Fatalf("memory create: %v", err)
	}
	now = now.Add(2 * time.Minute)
	persistentLater := newPersistentTestService(t, store, cfg, now)
	sqliteStatus, err := persistentLater.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatalf("sqlite status: %v", err)
	}
	memoryStatus, err := memory.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatalf("memory status: %v", err)
	}
	if sqliteStatus.Eligible != memoryStatus.Eligible || sqliteStatus.Reason != memoryStatus.Reason || sqliteStatus.CooldownRemainingSeconds != memoryStatus.CooldownRemainingSeconds || sqliteStatus.NextEligibleTime != memoryStatus.NextEligibleTime {
		t.Fatalf("backend cooldown mismatch: sqlite=%+v memory=%+v", sqliteStatus, memoryStatus)
	}
	if sqliteStatus.Eligible || sqliteStatus.CooldownRemainingSeconds != 480 {
		t.Fatalf("unexpected cooldown result: %+v", sqliteStatus)
	}
}
