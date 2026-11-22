package faucet

import (
	"context"
	"testing"
	"time"
)

// Iter1889: both public adapters must return the original payout for a
// repeated idempotency key and must not publish a second history entry.
func TestParity1889IdempotentReplayKeepsSingleClaim(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	now := persistentTestNow()
	addr := persistentTestAddress()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	disk := newPersistentTestService(t, store, cfg, now)
	mem := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	mem.SetClaimIDGenerator(func() (string, error) { return "claim_test_a", nil })
	for name, svc := range map[string]ReadService{"sqlite": disk, "memory": mem} {
		t.Run(name, func(t *testing.T) {
			req := ClaimRequest{Address: addr, IdempotencyKey: "iter1889-replay"}
			first, err := svc.CreateClaim(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			second, err := svc.CreateClaim(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if first.ID != second.ID || first.AmountWei != second.AmountWei || first.TokenID != second.TokenID {
				t.Fatalf("idempotency replay changed payout: first=%+v second=%+v", first, second)
			}
			history, err := svc.AddressHistory(context.Background(), addr, 10, 0)
			if err != nil {
				t.Fatal(err)
			}
			if len(history.Claims) != 1 || history.Claims[0].ID != first.ID {
				t.Fatalf("replay duplicated claim: %+v", history)
			}
		})
	}
}
