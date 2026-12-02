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

func rateLimitConfig5657() config.Config {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.RateLimitIPPerHour = 0
	cfg.RateLimitAddrPerDay = 0
	cfg.DefaultTokenID = "native"
	cfg.Tokens = []config.TokenConfig{
		{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7)},
		{ID: "other", Symbol: "OTHER", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(7)},
	}
	return cfg
}

func TestIter5657InMemoryAddressAcceptedClaimsObserveRollingDailyLimit(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay = 1
	now := time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC)
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	ctx := context.Background()
	addr := persistentTestAddress()
	req := ClaimRequest{Address: addr, TokenID: "native", IdempotencyKey: "rate-first-5657"}
	first, err := svc.CreateClaim(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "native", IdempotencyKey: "rate-second-5657"})
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("accepted-claim address cap bypassed: %v", err)
	}
	var ce *ClaimError
	if !errors.As(err, &ce) || ce.RetryAfterSeconds != 86400 {
		t.Fatalf("unexpected rate retry metadata %+v", ce)
	}
	replay, err := svc.CreateClaim(ctx, req)
	if err != nil || replay.ID != first.ID {
		t.Fatalf("idempotent replay should not consume new quota: %+v %v", replay, err)
	}
	now = now.Add(24 * time.Hour)
	next, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "native", IdempotencyKey: "rate-second-5657"})
	if err != nil || next.ID == first.ID {
		t.Fatalf("rolling-window expiry did not restore allowance: %+v %v", next, err)
	}
}

func TestIter5658InMemoryIPFingerprintLimitsAreTokenScoped(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitIPPerHour = 1
	now := time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC)
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	ctx := context.Background()
	mk := func(id string, addr common.Address, token, ip, fp string) ClaimRequest {
		return ClaimRequest{Address: addr, TokenID: token, RemoteIP: ip, Fingerprint: fp, IdempotencyKey: id}
	}
	firstAddr := persistentTestAddress()
	secondAddr := persistentSecondTestAddress()
	if _, err := svc.CreateClaim(ctx, mk("rate-native-5658", firstAddr, "native", "192.0.2.1", "aBc")); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateClaim(ctx, mk("rate-ip-denied-5658", secondAddr, "native", "192.0.2.1", "different")); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("same token/IP must be limited: %v", err)
	}
	if _, err := svc.CreateClaim(ctx, mk("rate-fp-denied-5658", secondAddr, "native", "192.0.2.2", "ABC")); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("same token/fingerprint must be limited: %v", err)
	}
	if _, err := svc.CreateClaim(ctx, mk("rate-other-5658", secondAddr, "other", "192.0.2.1", "abc")); err != nil {
		t.Fatalf("other token must have independent quota: %v", err)
	}
	now = now.Add(time.Hour)
	if _, err := svc.CreateClaim(ctx, mk("rate-hour-later-5658", secondAddr, "native", "192.0.2.1", "aBc")); err != nil {
		t.Fatalf("rolling hour should expire token scoped IP and fingerprint: %v", err)
	}
}

func TestIter5659InMemoryConcurrentRateLimitCannotOversubscribe(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay = 2
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC) })
	addr := persistentTestAddress()
	var wg sync.WaitGroup
	errorsOut := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: addr, IdempotencyKey: "rate-concurrent-5659-" + string(rune('a'+n))})
			errorsOut <- err
		}(i)
	}
	wg.Wait()
	close(errorsOut)
	granted, limited := 0, 0
	for err := range errorsOut {
		if err == nil {
			granted++
		} else if errors.Is(err, ErrRateLimited) {
			limited++
		} else {
			t.Fatalf("unexpected claim error: %v", err)
		}
	}
	if granted != 2 || limited != 10 || len(svc.claimsByID) != 2 || len(svc.claimIDsByIdem) != 2 {
		t.Fatalf("quota race: granted=%d limited=%d claims=%d keys=%d", granted, limited, len(svc.claimsByID), len(svc.claimIDsByIdem))
	}
}

func TestIter5660InMemoryRejectedProofDoesNotReserveRateQuota(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay = 1
	svc := NewInMemoryReadService(cfg)
	addr := persistentTestAddress()
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: addr, WalletChallengeID: "not-a-challenge", WalletSignature: "0xdead"}); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("invalid proof expected: %v", err)
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: addr, IdempotencyKey: "valid-5660"}); err != nil {
		t.Fatalf("rejected proof consumed quota: %v", err)
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: addr, IdempotencyKey: "denied-5660"}); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("valid accepted claim did not consume quota: %v", err)
	}
}

func TestIter5664InMemoryClockRollbackCannotEvadeAcceptedClaimQuota(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay = 1
	acceptedAt := time.Date(2026, 12, 1, 23, 55, 0, 0, time.UTC)
	now := acceptedAt
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	addr := persistentTestAddress()
	ctx := context.Background()
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, IdempotencyKey: "rollback-first-5664"}); err != nil {
		t.Fatal(err)
	}
	// Host clock moving backwards must never erase the recorded quota.
	now = acceptedAt.Add(-10 * time.Minute)
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, IdempotencyKey: "rollback-second-5664"})
	var ce *ClaimError
	if !errors.Is(err, ErrRateLimited) || !errors.As(err, &ce) || ce.RetryAfterSeconds != 87000 {
		t.Fatalf("rollback improperly erased quota or retry, error=%v", err)
	}
	now = acceptedAt.Add(24 * time.Hour)
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, IdempotencyKey: "rollback-second-5664"}); err != nil {
		t.Fatalf("expired window must restore quota despite prior rollback: %v", err)
	}
}
