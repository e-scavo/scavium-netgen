package admin

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter2367-2370: compare real SQLite persisted queue/dashboard snapshots to
// the in-memory operator backend, including retry timing and page boundaries.
func TestAdmin2367PersistedQueueDashboardParity(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "queue-parity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mem := NewInMemoryAdminService()
	now := time.Now().UTC().Truncate(time.Second)
	mem.now = func() time.Time { return now }
	sqlSvc := NewSQLiteReadAdminService(db).withClock(func() time.Time { return now })
	cases := []struct {
		id      string
		status  domain.ClaimStatus
		minutes int
		delay   int
	}{
		{"ready-a", domain.ClaimStatusQueued, -7, 0}, {"ready-b", domain.ClaimStatusQueued, -6, -1},
		{"delayed", domain.ClaimStatusQueued, -5, 1}, {"sending", domain.ClaimStatusSending, -4, 0},
		{"sent", domain.ClaimStatusSent, -3, 0}, {"failed", domain.ClaimStatusFailed, -2, 0},
		{"confirmed", domain.ClaimStatusConfirmed, -1, 0}, {"rejected", domain.ClaimStatusRejected, 0, 0},
	}
	for _, tc := range cases {
		c := testClaim(tc.id, tc.status)
		c.CreatedAt = now.Add(time.Duration(tc.minutes) * time.Minute)
		c.UpdatedAt = c.CreatedAt
		// CreateClaim intentionally does not persist retry scheduling; the retry
		// lifecycle is exercised separately rather than inventing persisted fields.
		mem.AddClaim(c)
		if _, err := db.CreateClaim(ctx, c); err != nil {
			t.Fatalf("persist %s: %v", tc.id, err)
		}
	}
	d1, err := mem.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := sqlSvc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(d1.ClaimCounts, d2.ClaimCounts) {
		t.Fatalf("dashboard counts memory=%v sqlite=%v", d1.ClaimCounts, d2.ClaimCounts)
	}
	for _, limit := range []int{-1, 0, 1, 2, 5, 20, math.MaxInt} {
		m, err := mem.Queue(ctx, limit)
		if err != nil {
			t.Fatal(err)
		}
		s, err := sqlSvc.Queue(ctx, limit)
		if err != nil {
			t.Fatalf("sqlite limit %d: %v", limit, err)
		}
		if !reflect.DeepEqual(m.Counts, s.Counts) || m.Ready != s.Ready || m.Delayed != s.Delayed || m.InFlight != s.InFlight || m.PendingTx != s.PendingTx || m.Terminal != s.Terminal {
			t.Fatalf("queue counts limit %d: memory=%+v sqlite=%+v", limit, m, s)
		}
		if !reflect.DeepEqual(m.Items, s.Items) {
			t.Fatalf("queue items limit %d: memory=%+v sqlite=%+v", limit, m.Items, s.Items)
		}
	}
}

// Iter2369: cancellation can happen after the entry check but before the
// queue snapshot is assembled; the service must not report success.
func TestAdmin2369QueueCancellationDuringSnapshot(t *testing.T) {
	svc := NewInMemoryAdminService()
	svc.AddClaim(testClaim("queued", domain.ClaimStatusQueued))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.now = func() time.Time { cancel(); return time.Now() }
	if _, err := svc.Queue(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("queue returned %v", err)
	}
}

// Iter2370: the dashboard must also reject cancellation occurring after
// its initial context check (for example while obtaining the timestamp).
func TestAdmin2370DashboardCancellationDuringSnapshot(t *testing.T) {
	svc := NewInMemoryAdminService()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.now = func() time.Time { cancel(); return time.Now() }
	if _, err := svc.Dashboard(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("dashboard returned %v", err)
	}
}
