package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter5673AddressEligibilityReflectsAcceptedRateLimitAndTokenScope(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay = 1
	at := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	now := at
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	addr := persistentTestAddress()
	ctx := context.Background()
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "native", IdempotencyKey: "5673-native"}); err != nil {
		t.Fatal(err)
	}
	status, err := svc.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	if status.Eligible || status.Reason != "rate_limited" || len(status.Tokens) != 2 || status.Tokens[0].Eligible || status.Tokens[0].Reason != "rate_limited" || !status.Tokens[1].Eligible || status.Tokens[0].NextEligibleTime != at.Add(24*time.Hour).Format(time.RFC3339) {
		t.Fatalf("address status contradicted claim admission: %+v", status)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "native", IdempotencyKey: "5673-denied"}); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("writer disagreement: %v", err)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "other", IdempotencyKey: "5673-other"}); err != nil {
		t.Fatalf("other token must remain eligible: %v", err)
	}
	now = at.Add(24 * time.Hour)
	status, err = svc.AddressStatus(ctx, addr)
	if err != nil || !status.Eligible || !status.Tokens[0].Eligible {
		t.Fatalf("24h expiry must restore eligibility: %+v %v", status, err)
	}
}

func TestIter5674RateLimitKeysCanonicalizeEquivalentIPAddresses(t *testing.T) {
	const scope = "token:native:"
	for _, variants := range [][]string{
		{"2001:0db8:0:0:0:0:0:0001", "2001:db8::1"},
		{"::ffff:192.0.2.9", "192.0.2.9"},
	} {
		if a, b := rateLimitKey(scope, "ip", variants[0]), rateLimitKey(scope, "ip", variants[1]); a != b {
			t.Fatalf("equivalent IPs split quota: %q != %q", a, b)
		}
	}
	if rateLimitKey(scope, "fp", " UserA ") != scope+"fp:usera" {
		t.Fatal("fingerprint normalization changed")
	}
	cfg := rateLimitConfig5657()
	cfg.RateLimitIPPerHour = 1
	svc := NewInMemoryReadService(cfg)
	first := persistentTestAddress()
	second := common.HexToAddress("0x3333333333333333333333333333333333333333")
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: first, TokenID: "native", RemoteIP: "2001:0db8:0:0:0:0:0:0001"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: second, TokenID: "native", RemoteIP: "2001:db8::1"}); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("alias IP bypassed IP quota: %v", err)
	}
}

// The durable limiter also derives its IP keys with rateLimitKey. Verify that
// the shared canonicalization prevents an alias replay across two claimers.
func TestIter5676SQLiteIPLimitCanonicalAcrossDirectServiceCallers(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.RateLimitIPPerHour = 1
	cfg.RateLimitAddrPerDay = 100
	svc := newPersistentTestService(t, store, cfg, time.Now().UTC().Add(-2*time.Second))
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), RemoteIP: "2001:0db8:0:0:0:0:0:0001"}); err != nil {
		t.Fatalf("first durable claim: %v", err)
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentSecondTestAddress(), RemoteIP: "2001:db8::1"}); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("durable IP alias bypassed quota: %v", err)
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentSecondTestAddress(), RemoteIP: "2001:db8::2"}); err != nil {
		t.Fatalf("different IP incorrectly blocked: %v", err)
	}
}

func TestIter5677AddressRateLimitClockRollbackAndCooldownPriority(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay = 1
	cfg.CooldownSeconds = 120
	at := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	now := at
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	addr := persistentTestAddress()
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: addr}); err != nil {
		t.Fatal(err)
	}
	now = at.Add(-time.Hour)
	st, err := svc.AddressStatus(context.Background(), addr)
	if err != nil || st.Eligible || st.Reason != "cooldown_active" || st.Tokens[0].Reason != "cooldown_active" {
		t.Fatalf("cooldown priority/rollback: %+v, %v", st, err)
	}
	now = at.Add(121 * time.Second)
	st, err = svc.AddressStatus(context.Background(), addr)
	if err != nil || st.Eligible || st.Reason != "rate_limited" || st.CooldownRemainingSeconds != 0 {
		t.Fatalf("rate gate after cooldown: %+v, %v", st, err)
	}
	now = at.Add(24 * time.Hour)
	st, err = svc.AddressStatus(context.Background(), addr)
	if err != nil || !st.Eligible || st.Reason != "eligible" {
		t.Fatalf("expiry: %+v, %v", st, err)
	}
}
