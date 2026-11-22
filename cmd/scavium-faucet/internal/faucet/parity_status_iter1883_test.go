package faucet

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

// Iter1883-1884: status must expose identical values with an injected clock
// and must fail closed on canceled requests in both implementations.
func TestParity1883StatusAndCancellation(t *testing.T) {
	cfg := persistentTestConfig()
	now := persistentTestNow().UTC().Truncate(time.Second)
	store := openPersistentTestStore(t, "")
	defer store.Close()
	disk := newPersistentTestService(t, store, cfg, now)
	mem := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	a, err := disk.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b, err := mem.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("status parity: persistent=%+v memory=%+v", a, b)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for name, svc := range map[string]ReadService{"sqlite": disk, "memory": mem} {
		if _, err := svc.Status(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("%s canceled status: %v", name, err)
		}
	}
}
