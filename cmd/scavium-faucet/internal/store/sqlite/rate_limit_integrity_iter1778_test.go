package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestRateLimiter1778InvalidInputsFailClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	cases := []struct {
		name, key string
		limit     int
		window    time.Duration
		nilCtx    bool
	}{
		{name: "zero window", key: "ip:a", limit: 1, window: 0},
		{name: "negative window", key: "ip:a", limit: 1, window: -time.Second},
		{name: "subsecond window", key: "ip:a", limit: 1, window: time.Millisecond},
		{name: "fractional window", key: "ip:a", limit: 1, window: time.Second + time.Millisecond},
		{name: "zero limit", key: "ip:a", limit: 0, window: time.Second},
		{name: "negative limit", key: "ip:a", limit: -1, window: time.Second},
		{name: "empty key", key: "", limit: 1, window: time.Second},
		{name: "blank key", key: "  ", limit: 1, window: time.Second},
		{name: "ambiguous key", key: " ip:a ", limit: 1, window: time.Second},
		{name: "nil context", key: "ip:a", limit: 1, window: time.Second, nilCtx: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			if tc.nilCtx {
				ctx = nil
			}
			if _, err := s.Allow(ctx, tc.key, tc.limit, tc.window); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	var count int
	if err := s.db.QueryRow(`SELECT count(*) FROM rate_limits`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("invalid inputs changed database: %d, %v", count, err)
	}
	var nilStore *Store
	if _, err := nilStore.Allow(context.Background(), "ip:a", 1, time.Second); err == nil {
		t.Fatal("nil store accepted")
	}
}

func TestRateLimiter1779CorruptCountersFailClosed(t *testing.T) {
	for _, tc := range []struct{ name, sqlValue string }{
		{"overflow", "9223372036854775807"},
		{"negative", "-1"},
		{"blob", "X'31'"},
		{"real", "1.5"},
		{"text", "'not-a-number'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.Allow(ctx, "ip:corrupt", 3, time.Hour); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE rate_limits SET count = ` + tc.sqlValue + ` WHERE limit_key = 'ip:corrupt'`); err != nil {
				t.Fatal(err)
			}
			var beforeType, beforeValue string
			if err := s.db.QueryRow(`SELECT typeof(count), quote(count) FROM rate_limits WHERE limit_key='ip:corrupt'`).Scan(&beforeType, &beforeValue); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Allow(ctx, "ip:corrupt", 3, time.Hour); err == nil {
				t.Fatal("corrupt counter accepted")
			}
			var afterType, afterValue string
			if err := s.db.QueryRow(`SELECT typeof(count), quote(count) FROM rate_limits WHERE limit_key='ip:corrupt'`).Scan(&afterType, &afterValue); err != nil {
				t.Fatal(err)
			}
			if beforeType != afterType || beforeValue != afterValue {
				t.Fatalf("counter mutated: %s %s => %s %s", beforeType, beforeValue, afterType, afterValue)
			}
		})
	}
}

// Iter1780: separate processes observe the same durable counter, and
// corruption injected by one connection must fail closed on the other.
func TestRateLimiter1780CrossConnectionCounterIntegrity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared-rate.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if err := first.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	for i, s := range []*Store{first, second, first} {
		d, err := s.Allow(ctx, "ip:shared", 2, time.Hour)
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if d.Allowed != (i < 2) {
			t.Fatalf("call %d allowed=%v", i, d.Allowed)
		}
	}
	if _, err := first.db.Exec(`UPDATE rate_limits SET count = X'31' WHERE limit_key = 'ip:shared'`); err != nil {
		t.Fatal(err)
	}
	if _, err := second.Allow(ctx, "ip:shared", 2, time.Hour); err == nil {
		t.Fatal("second connection accepted corrupted counter")
	}
	var kind string
	if err := first.db.QueryRow(`SELECT typeof(count) FROM rate_limits WHERE limit_key = 'ip:shared'`).Scan(&kind); err != nil || kind != "blob" {
		t.Fatalf("counter mutated: %s %v", kind, err)
	}
}
