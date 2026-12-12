package sqlite

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// A valid bucket may be committed while an earlier Allow waits for a
// connection. WaitCount establishes that the earlier caller is waiting;
// no test hook or artificial clock is required.
func TestRateLimiter6569_1WriterClockAfterPoolWait(t *testing.T) {
	s, _, err := openDurableTestFixture6568_1(t, "rate-clock.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	s.db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	held, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	before := s.db.Stats().WaitCount
	result := make(chan error, 1)
	const key = "clock-pool-wait"
	const window = 24 * time.Hour
	go func() {
		decision, err := s.Allow(ctx, key, 2, window)
		if err == nil && (!decision.Allowed || decision.Remaining != 0) {
			err = fmt.Errorf("incorrect quota decision: %+v", decision)
		}
		result <- err
	}()
	for s.db.Stats().WaitCount == before {
		select {
		case <-ctx.Done():
			t.Fatal("rate writer did not wait for the connection")
		case <-time.After(time.Millisecond):
		}
	}
	now := time.Now().UTC()
	start := time.Unix(now.Unix()/86400*86400, 0).UTC()
	if _, err := held.ExecContext(ctx, `INSERT INTO rate_limits
        (limit_key,window_start,window_seconds,count,created_at,updated_at)
        VALUES (?,?,86400,1,?,?)`, key, formatTime(start), formatTime(now), formatTime(now)); err != nil {
		t.Fatal(err)
	}
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var count int
	var created, updated string
	if err := s.db.QueryRowContext(ctx, `SELECT count,created_at,updated_at FROM rate_limits WHERE limit_key=?`, key).Scan(&count, &created, &updated); err != nil {
		t.Fatal(err)
	}
	c, e := parseTime(created)
	u, e2 := parseTime(updated)
	if count != 2 || e != nil || e2 != nil || u.Before(c) {
		t.Fatalf("counter chronology: %d %q %q", count, created, updated)
	}
}

// Exercise real contending writers across independent Store instances. The
// quota must be shared, and there must be no false chronology rejection.
func TestRateLimiter6569_1ConcurrentStoresKeepQuota(t *testing.T) {
	first, path, err := openDurableTestFixture6568_1(t, "rate-concurrent.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	start := make(chan struct{})
	type outcome struct {
		allowed bool
		err     error
	}
	results := make(chan outcome, 6)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		store := first
		if i%2 == 1 {
			store = second
		}
		go func(s *Store) {
			defer wg.Done()
			<-start
			d, e := s.Allow(ctx, "clock-cross-store", 3, 24*time.Hour)
			results <- outcome{d.Allowed, e}
		}(store)
	}
	close(start)
	wg.Wait()
	close(results)
	allowed := 0
	for r := range results {
		if r.err != nil {
			t.Errorf("concurrent quota error: %v", r.err)
		}
		if r.allowed {
			allowed++
		}
	}
	var count int
	if err := first.db.QueryRowContext(ctx, `SELECT count FROM rate_limits WHERE limit_key='clock-cross-store'`).Scan(&count); err != nil || count != 6 || allowed != 3 {
		t.Fatalf("count=%d allowed=%d err=%v", count, allowed, err)
	}
}
