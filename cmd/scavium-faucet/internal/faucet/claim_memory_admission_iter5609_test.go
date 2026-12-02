package faucet

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter5609InMemoryWriterEnforcesNextPayoutQuotaAtomically(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(80)
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(80)}}
	service := NewInMemoryReadService(cfg)
	ctx := context.Background()
	first := persistentTestAddress()
	second := common.HexToAddress("0x1111111111111111111111111111111111111111")
	original, err := service.CreateClaim(ctx, ClaimRequest{Address: first, IdempotencyKey: "first-5609"})
	if err != nil {
		t.Fatal(err)
	}
	status, err := service.AddressStatus(ctx, second)
	if err != nil {
		t.Fatal(err)
	}
	if status.Eligible || status.Reason != "daily_budget_exceeded" {
		t.Fatalf("status does not reject second payout: %+v", status)
	}
	_, err = service.CreateClaim(ctx, ClaimRequest{Address: second, IdempotencyKey: "second-5609"})
	if !errors.Is(err, ErrDailyBudgetExceeded) {
		t.Fatalf("second payout must fail atomically with budget: %v", err)
	}
	if len(service.claimsByID) != 1 || len(service.claimIDsByIdem) != 1 {
		t.Fatalf("denied claim left side effects: %d / %d", len(service.claimsByID), len(service.claimIDsByIdem))
	}
	replay, err := service.CreateClaim(ctx, ClaimRequest{Address: first, IdempotencyKey: "first-5609"})
	if err != nil || replay.ID != original.ID {
		t.Fatalf("budget denial must preserve idempotent replay: %+v %v", replay, err)
	}
}

func TestIter5610InMemoryWriterEnforcesCooldownAndExpiry(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 600
	cfg.DailyBudgetWei = nil
	when := time.Now().UTC().Add(-time.Hour)
	service := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return when })
	addr := persistentTestAddress()
	first, err := service.CreateClaim(context.Background(), ClaimRequest{Address: addr, IdempotencyKey: "first-5610"})
	if err != nil {
		t.Fatal(err)
	}
	when = when.Add(60 * time.Second)
	_, err = service.CreateClaim(context.Background(), ClaimRequest{Address: addr, IdempotencyKey: "second-5610"})
	if !errors.Is(err, ErrCooldownActive) {
		t.Fatalf("cooldown bypass: %v", err)
	}
	var ce *ClaimError
	if !errors.As(err, &ce) || ce.RetryAfterSeconds != 540 {
		t.Fatalf("incorrect cooldown: %+v", ce)
	}
	replay, err := service.CreateClaim(context.Background(), ClaimRequest{Address: addr, IdempotencyKey: "first-5610"})
	if err != nil || replay.ID != first.ID {
		t.Fatalf("idempotent replay during cooldown: %+v %v", replay, err)
	}
	when = when.Add(540 * time.Second)
	next, err := service.CreateClaim(context.Background(), ClaimRequest{Address: addr, IdempotencyKey: "second-5610"})
	if err != nil || next.ID == first.ID {
		t.Fatalf("at cooldown boundary should succeed: %+v %v", next, err)
	}
}

func TestIter5611InMemoryTokenScopedAdmissibilityParity(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 3600
	cfg.Tokens = []config.TokenConfig{
		{ID: "other", Symbol: "OTHER", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(5), DailyBudgetWei: big.NewInt(5)},
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(84)},
	}
	svc := NewInMemoryReadService(cfg)
	ctx := context.Background()
	addr := persistentTestAddress()
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "other"}); err != nil {
		t.Fatal(err)
	}
	status, err := svc.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Eligible || status.Tokens[0].Eligible || !status.Tokens[1].Eligible {
		t.Fatalf("token statuses: %+v", status)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "other"}); !errors.Is(err, ErrCooldownActive) {
		t.Fatalf("same token should cool down: %v", err)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr}); err != nil {
		t.Fatalf("independent default token claim: %v", err)
	}
}

// The quota decision and the committed accounting timestamp must share one
// clock snapshot. Crossing midnight inside a claim must not charge another day.
func TestIter5612InMemoryAdmissionAndClaimShareClockInstant(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(42)
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(42)}}
	start := time.Date(2026, 12, 1, 23, 59, 59, 0, time.UTC)
	later := start.Add(2 * time.Second)
	calls := 0
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time {
		calls++
		if calls == 1 {
			return start
		}
		return later
	})
	first, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()})
	if err != nil {
		t.Fatal(err)
	}
	if first.CreatedAt != start.Format(time.RFC3339) {
		t.Fatalf("accounting timestamp drift: got %s want %s", first.CreatedAt, start.Format(time.RFC3339))
	}
	next, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: common.HexToAddress("0x1111111111111111111111111111111111111111")})
	if err != nil || next.CreatedAt != later.Format(time.RFC3339) {
		t.Fatalf("next UTC day quota must reset: %+v %v", next, err)
	}
}

func TestIter5613InMemoryParallelClaimsCannotOverspendBudget(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = big.NewInt(84)
	cfg.Tokens = []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(42), DailyBudgetWei: big.NewInt(84)}}
	svc := NewInMemoryReadService(cfg)
	const n = 12
	type result struct{ err error }
	results := make(chan result, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var a common.Address
			a[19] = byte(i + 1)
			_, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: a})
			results <- result{err: err}
		}(i)
	}
	wg.Wait()
	close(results)
	accepted, denied := 0, 0
	for r := range results {
		if r.err == nil {
			accepted++
		} else if errors.Is(r.err, ErrDailyBudgetExceeded) {
			denied++
		} else {
			t.Fatalf("unexpected result %v", r.err)
		}
	}
	if accepted != 2 || denied != n-2 || len(svc.claimsByID) != 2 {
		t.Fatalf("non-atomic quota: accepted=%d denied=%d stored=%d", accepted, denied, len(svc.claimsByID))
	}
	status, err := svc.AddressStatus(context.Background(), common.HexToAddress("0x1111111111111111111111111111111111111111"))
	if err != nil {
		t.Fatal(err)
	}
	if status.Eligible || status.DailyBudget == nil || status.DailyBudget.RemainingWei != "0" {
		t.Fatalf("inconsistent budget after contention: %+v", status)
	}
}
