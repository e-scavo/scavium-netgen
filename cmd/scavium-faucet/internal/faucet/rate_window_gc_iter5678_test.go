package faucet

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter5678ExpiredPerIdentityRateLimitWindowsAreReclaimed(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay, cfg.RateLimitIPPerHour = 1, 1
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	now := at
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	ctx := context.Background()
	makeClaim := func(i int) error {
		a := common.BytesToAddress([]byte{byte(i/255 + 1), byte(i%255 + 1)})
		_, err := svc.CreateClaim(ctx, ClaimRequest{
			Address:        a,
			RemoteIP:       fmt.Sprintf("2001:db8::%x", i+1),
			Fingerprint:    fmt.Sprintf("fp-%d", i),
			IdempotencyKey: fmt.Sprintf("5678-key-%d", i),
		})
		return err
	}
	for i := 0; i < 40; i++ {
		if err := makeClaim(i); err != nil {
			t.Fatalf("first batch %d: %v", i, err)
		}
	}
	if n := len(svc.acceptedRateLimitEvents5661); n != 120 {
		t.Fatalf("expected 3 quota keys per claim; got %d", n)
	}
	now = at.Add(25 * time.Hour)
	for i := 40; i < 80; i++ {
		if err := makeClaim(i); err != nil {
			t.Fatalf("second batch %d: %v", i, err)
		}
	}
	// Reclamation is amortized, not necessarily immediate: old identities
	// must no longer make storage proportional to all historical windows.
	if n := len(svc.acceptedRateLimitEvents5661); n > 135 {
		t.Fatalf("expired rate identities retained forever: %d keys", n)
	}
	_, err := svc.CreateClaim(ctx, ClaimRequest{Address: common.BytesToAddress([]byte{1, 41}), RemoteIP: "2001:db8::29", Fingerprint: "fp-40", IdempotencyKey: "5678-new-attempt"})
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("live rate identity was removed: %v", err)
	}
}

func TestIter5679QuotaReclamationRetainsFutureEventsAfterClockRollback(t *testing.T) {
	cfg := rateLimitConfig5657()
	cfg.RateLimitAddrPerDay = 1
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	now := at
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	a := common.BytesToAddress([]byte{1})
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: a}); err != nil {
		t.Fatal(err)
	}
	now = at.Add(-3 * time.Hour)
	for i := 0; i < 80; i++ {
		b := common.BytesToAddress([]byte{byte(i/255 + 2), byte(i%255 + 1)})
		if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: b}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: a}); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("rollback reclamation deleted future quota: %v", err)
	}
}
