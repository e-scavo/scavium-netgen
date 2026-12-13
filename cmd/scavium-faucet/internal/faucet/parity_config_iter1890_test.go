package faucet

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

// Iter1890-1891: configuration is an operational public contract, not a
// best-effort snapshot. Both adapters must agree on the default policy and
// reject requests canceled before the read begins.
func TestParity1890ConfigAndCancellation(t *testing.T) {
	cfg := persistentTestConfig()
	now := persistentTestNow().UTC().Truncate(time.Second)
	store := openPersistentTestStore(t, "")
	defer store.Close()
	disk := newPersistentTestService(t, store, cfg, now)
	mem := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	a, err := disk.Config(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	b, err := mem.Config(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("config parity: sqlite=%+v memory=%+v", a, b)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for name, svc := range map[string]ReadService{"sqlite": disk, "memory": mem} {
		if _, err := svc.Config(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("%s canceled config: %v", name, err)
		}
	}
}
