package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiter1782ExactIntegerWindows(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	for _, w := range []time.Duration{time.Second, 90 * time.Second, 24 * time.Hour, 87600 * time.Hour} {
		d, err := s.Allow(context.Background(), w.String(), 2, w)
		if err != nil || !d.Allowed {
			t.Fatalf("window %v: %+v %v", w, d, err)
		}
		var secs int64
		if err := s.db.QueryRow(`SELECT window_seconds FROM rate_limits WHERE limit_key=?`, w.String()).Scan(&secs); err != nil || secs != int64(w/time.Second) {
			t.Fatalf("window %v secs=%d err=%v", w, secs, err)
		}
	}
}

func TestRateLimiter1783CorruptBucketChronologyRollsBack(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"invalid-created", `UPDATE rate_limits SET created_at='not-a-time'`},
		{"future-created", `UPDATE rate_limits SET created_at='2999-01-01T00:00:00Z'`},
		{"updated-before-created", `UPDATE rate_limits SET updated_at='2000-01-01T00:00:00Z'`},
		{"blob-created", `UPDATE rate_limits SET created_at=X'3132'`},
		{"real-updated", `UPDATE rate_limits SET updated_at=3.14`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			if _, err := s.Allow(context.Background(), "ip:chronology", 2, time.Hour); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(tc.mutation); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Allow(context.Background(), "ip:chronology", 2, time.Hour); err == nil {
				t.Fatal("corrupt bucket accepted")
			}
			var count int
			if err := s.db.QueryRow(`SELECT count FROM rate_limits WHERE limit_key='ip:chronology'`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("partial increment: %d %v", count, err)
			}
		})
	}
}
