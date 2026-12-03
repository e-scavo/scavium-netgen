package faucet

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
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
	// Parity must compare claims anchored to the SAME event time. The
	// production SQLite admission path records its approval with the real
	// wall clock; under a saturated test runner that approval can occur more
	// than one second after the injected CreatedAt clock. That is meaningful
	// approval evidence, not an AddressStatus parity defect. Seed the narrow
	// parity witness with identical persisted CreatedAt timestamps instead;
	// separate approval-provenance tests exercise the production writer.
	seed := domain.Claim{
		ID: "claim_sqlite_1635", Address: addr, TokenID: "native",
		TokenType: domain.TokenTypeNative, AmountWei: big.NewInt(42),
		Status: domain.ClaimStatusQueued, CreatedAt: now, UpdatedAt: now,
	}
	if _, err := store.CreateClaim(ctx, seed); err != nil {
		t.Fatalf("sqlite seed: %v", err)
	}
	memory := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	memory.SetClaimIDGenerator(func() (string, error) { return "claim_memory_1635", nil })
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
