package admin

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2363-2365: the in-memory admin read surfaces must reject canceled
// requests just as the SQLite QueryContext-based read surfaces do.
func TestAdmin2363DashboardQueueAuditRejectInvalidContext(t *testing.T) {
	s := NewInMemoryAdminService()
	s.AddClaim(testClaim("claim", domain.ClaimStatusQueued))
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, ctx := range []context.Context{nil, canceled} {
		_, err := s.Dashboard(ctx)
		if err == nil {
			t.Fatal("Dashboard accepted invalid context")
		}
		if ctx != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("Dashboard: %v", err)
		}
		_, err = s.Queue(ctx, 2)
		if err == nil {
			t.Fatal("Queue accepted invalid context")
		}
		if ctx != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("Queue: %v", err)
		}
		_, err = s.RecentAuditLog(ctx, 2)
		if err == nil {
			t.Fatal("RecentAuditLog accepted invalid context")
		}
		if ctx != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("RecentAuditLog: %v", err)
		}
	}
}

// Iter2366: sorting must be stable for tied timestamps, and queue totals
// must not change when the page size changes or the snapshot is repeated.
func TestAdmin2366QueueStablePageAndTotals(t *testing.T) {
	s := NewInMemoryAdminService()
	now := time.Now().UTC().Truncate(time.Second)
	for _, id := range []string{"z", "b", "a"} {
		claim := testClaim(id, domain.ClaimStatusQueued)
		claim.UpdatedAt = now
		s.AddClaim(claim)
	}
	ctx := context.Background()
	full, err := s.Queue(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(full.Items) != 3 {
		t.Fatalf("full items: %d", len(full.Items))
	}
	for i, id := range []string{"a", "b", "z"} {
		if full.Items[i].ID != id {
			t.Fatalf("index %d got %s want %s", i, full.Items[i].ID, id)
		}
	}
	for n := 0; n < 10; n++ {
		page, err := s.Queue(ctx, 2)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(page.Items, full.Items[:2]) {
			t.Fatalf("unstable page %d: %#v", n, page.Items)
		}
		if !reflect.DeepEqual(page.Counts, full.Counts) || page.Ready != full.Ready || page.Delayed != full.Delayed || page.InFlight != full.InFlight || page.PendingTx != full.PendingTx || page.Terminal != full.Terminal {
			t.Fatalf("totals changed at %d", n)
		}
	}
}
