package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestIter5714RateLimitSnapshotIsReadOnlyAndFailClosedOnCorruption(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key := "token:native:addr:0xabc5714"
	first, err := s.Allow(ctx, key, 1, time.Hour)
	if err != nil || !first.Allowed {
		t.Fatalf("first durable attempt: %+v %v", first, err)
	}
	now := time.Now().UTC()
	for i := 0; i < 4; i++ {
		limited, until, err := s.RateLimitExceededAt(ctx, key, 1, time.Hour, now)
		if err != nil || !limited || !until.After(now) {
			t.Fatalf("read %d: %v %v %v", i, limited, until, err)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count FROM rate_limits WHERE limit_key=?", key).Scan(&count); err != nil || count != 1 {
		t.Fatalf("reads consumed quota: %d %v", count, err)
	}
	limited, _, err := s.RateLimitExceededAt(ctx, key, 1, time.Hour, now.Add(time.Hour))
	if err != nil || limited {
		t.Fatalf("old bucket polluted next window: %v %v", limited, err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE rate_limits SET count=-1 WHERE limit_key=?", key); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.RateLimitExceededAt(ctx, key, 1, time.Hour, now); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("corrupt bucket accepted: %v", err)
	}
}
