package faucet

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5716PersistentRateLimitIsTokenScopedAndHonorsRuntimePolicy(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.RateLimitAddrPerDay = 1
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42)}, {ID: "other", Symbol: "O", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(5)}}
	ctx := context.Background()
	addr := persistentTestAddress()
	key := rateLimitKey("token:native:", "addr", addr.Hex())
	if decision, err := store.Allow(ctx, key, 1, 24*time.Hour); err != nil || !decision.Allowed {
		t.Fatalf("seed rate: %+v %v", decision, err)
	}
	svc := newPersistentTestService(t, store, cfg, persistentTestNow())
	status, err := svc.AddressStatus(ctx, addr)
	if err != nil || status.Eligible || status.Reason != "rate_limited" || len(status.Tokens) != 2 || status.Tokens[0].Eligible || !status.Tokens[1].Eligible {
		t.Fatalf("native limit masked independent token: %+v %v", status, err)
	}
	// The policy is mutable; raising its limit should not require clearing
	// persisted counter buckets, nor should reading status increment them.
	if err := store.SetRuntimePolicy(ctx, domain.RuntimePolicy{RateLimitAddrPerDay: 2}); err != nil {
		t.Fatal(err)
	}
	status, err = svc.AddressStatus(ctx, addr)
	if err != nil || !status.Eligible || status.Reason != "eligible" || status.RateLimitAddrPerDay != 2 || !status.Tokens[0].Eligible {
		t.Fatalf("runtime policy not reflected: %+v %v", status, err)
	}
}
