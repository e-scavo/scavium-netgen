package faucet

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Iter1912: clock callbacks are part of status assembly. Cancellation that
// arrives inside the callback must win over a superficially valid snapshot.
func TestParity1912StatusClockCancellation(t *testing.T) {
	cfg := persistentTestConfig()
	for _, tc := range []struct {
		name  string
		build func(func() time.Time) ReadService
	}{
		{"memory", func(now func() time.Time) ReadService { return NewInMemoryReadServiceWithClock(cfg, now) }},
		{"persistent", func(now func() time.Time) ReadService {
			return NewPersistentReadServiceWithClock(cfg, nil, nil, nil, now)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			svc := tc.build(func() time.Time { cancel(); return persistentTestNow() })
			if _, err := svc.Status(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation after clock callback, got %v", err)
			}
		})
	}
}

func TestParity1913CanceledCatalogBeforeMaterialization(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := persistentTestConfig()
	for name, svc := range map[string]ReadService{
		"memory":     NewInMemoryReadService(cfg),
		"persistent": NewPersistentReadServiceWithClock(cfg, nil, nil, nil, persistentTestNow),
	} {
		if _, err := svc.Tokens(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("%s: expected cancellation, got %v", name, err)
		}
	}
}
