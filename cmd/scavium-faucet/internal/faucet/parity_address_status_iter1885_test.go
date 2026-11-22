package faucet

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Iter1885-1886: both public adapters must reject canceled AddressStatus
// requests, including the case where the context is already canceled.
func TestParity1885AddressStatusCancellation(t *testing.T) {
	cfg := persistentTestConfig()
	now := persistentTestNow()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	disk := newPersistentTestService(t, store, cfg, now)
	mem := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, svc := range map[string]ReadService{"sqlite": disk, "memory": mem} {
		if _, err := svc.AddressStatus(ctx, persistentTestAddress()); !errors.Is(err, context.Canceled) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

// Iter1887: public catalog must also fail closed on a canceled context.
func TestParity1887TokensCancellation(t *testing.T) {
	cfg := persistentTestConfig()
	now := persistentTestNow()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	disk := newPersistentTestService(t, store, cfg, now)
	mem := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, svc := range map[string]ReadService{"sqlite": disk, "memory": mem} {
		if _, err := svc.Tokens(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
