package faucet

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A successful replay cannot bypass the same cancellation contract as a new claim.
func TestParity1897CanceledIdempotentReplayDoesNotMutate(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	now := persistentTestNow()
	addr := persistentTestAddress()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	disk := newPersistentTestService(t, store, cfg, now)
	mem := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	mem.SetClaimIDGenerator(func() (string, error) { return "claim_1897", nil })
	for name, svc := range map[string]ReadService{"sqlite": disk, "memory": mem} {
		t.Run(name, func(t *testing.T) {
			req := ClaimRequest{Address: addr, IdempotencyKey: "iter1897"}
			first, err := svc.CreateClaim(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err = svc.CreateClaim(ctx, req); !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled replay: %v", err)
			}
			second, err := svc.CreateClaim(context.Background(), req)
			if err != nil || first.ID != second.ID {
				t.Fatalf("replay changed claim: %+v %+v %v", first, second, err)
			}
			hist, err := svc.AddressHistory(context.Background(), addr, 10, 0)
			if err != nil || len(hist.Claims) != 1 {
				t.Fatalf("replay history: %+v %v", hist, err)
			}
		})
	}
}
