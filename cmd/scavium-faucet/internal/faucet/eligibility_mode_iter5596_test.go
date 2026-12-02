package faucet

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5596InMemoryOperationalModeIsEnforced(t *testing.T) {
	for _, mode := range []string{"paused", "maintenance", "active"} {
		t.Run(mode, func(t *testing.T) {
			cfg := testConfig()
			cfg.FaucetMode = mode
			cfg.CooldownSeconds = 0
			svc := NewInMemoryReadService(cfg)
			ctx := context.Background()
			health, err := svc.Status(ctx)
			if err != nil {
				t.Fatal(err)
			}
			status, err := svc.AddressStatus(ctx, persistentTestAddress())
			if err != nil {
				t.Fatal(err)
			}
			_, err = svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress()})
			want := mode == "active"
			if (health.Status == domain.FaucetStatusActive) != want || status.Eligible != want || len(status.Tokens) == 0 || status.Tokens[0].Eligible != want {
				t.Fatalf("mode=%s health=%+v status=%+v", mode, health, status)
			}
			if want && err != nil {
				t.Fatalf("active claim failed: %v", err)
			}
			if !want {
				if !errors.Is(err, ErrFaucetUnavailable) || status.Reason != "faucet_unavailable" || status.Tokens[0].Reason != "faucet_unavailable" {
					t.Fatalf("inactive claim=%v status=%+v", err, status)
				}
				hist, err := svc.AddressHistory(ctx, persistentTestAddress(), 10, 0)
				if err != nil || len(hist.Claims) != 0 {
					t.Fatalf("denied claim left state: %+v %v", hist, err)
				}
			}
		})
	}
}

func TestIter5597InMemoryPausedPreservesCommittedIdempotentReplay(t *testing.T) {
	cfg := testConfig()
	cfg.FaucetMode = "active"
	svc := NewInMemoryReadService(cfg)
	req := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "iter5597"}
	first, err := svc.CreateClaim(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	svc.mu.Lock()
	svc.cfg.FaucetMode = "paused"
	svc.mu.Unlock()
	again, err := svc.CreateClaim(context.Background(), req)
	if err != nil || again.ID != first.ID {
		t.Fatalf("historical replay when paused: %+v, %v", again, err)
	}
	_, err = svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentSecondTestAddress()})
	if !errors.Is(err, ErrFaucetUnavailable) {
		t.Fatalf("new claim should be blocked: %v", err)
	}
}
