package faucet

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5601DefaultSummaryParityAfterOtherTokenClaim(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.DefaultTokenID = "native"
	cfg.CooldownSeconds = 600
	cfg.DailyBudgetWei = big.NewInt(1000)
	cfg.Tokens = []config.TokenConfig{
		{ID: "other", Symbol: "ALT", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(5), DailyBudgetWei: big.NewInt(100)},
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(100)},
	}
	store := openPersistentTestStore(t, "")
	defer store.Close()
	// Iter5642: SQLite approval time is the durable commit instant. An
	// artificially backdated service clock is not equivalent to an in-memory
	// creation one minute earlier; compare both adapters using a current
	// creation clock before advancing their public view by one minute.
	now := persistentTestNow()
	clock := now
	memory := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return clock })
	durable := newPersistentTestService(t, store, cfg, now)
	ctx := context.Background()
	addr := persistentTestAddress()
	if _, err := memory.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "other"}); err != nil {
		t.Fatal(err)
	}
	if _, err := durable.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "other"}); err != nil {
		t.Fatal(err)
	}
	clock = now.Add(time.Minute)
	durable = newPersistentTestService(t, store, cfg, clock)
	a, err := memory.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	b, err := durable.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Eligible || !b.Eligible || a.Reason != "eligible" || b.Reason != "eligible" || a.CooldownRemainingSeconds != 0 || b.CooldownRemainingSeconds != 0 || len(a.Tokens) != 2 || len(b.Tokens) != 2 {
		t.Fatalf("bad summary parity: memory=%+v durable=%+v", a, b)
	}
	for i := range a.Tokens {
		if a.Tokens[i].TokenID != b.Tokens[i].TokenID || a.Tokens[i].Eligible != b.Tokens[i].Eligible || a.Tokens[i].Reason != b.Tokens[i].Reason || a.Tokens[i].CooldownRemainingSeconds != b.Tokens[i].CooldownRemainingSeconds {
			t.Fatalf("token %d inconsistent: %+v %+v", i, a.Tokens[i], b.Tokens[i])
		}
	}
	if !a.Tokens[1].Eligible || a.Tokens[0].Eligible {
		t.Fatalf("default should be available, other in cooldown: %+v", a.Tokens)
	}
}
