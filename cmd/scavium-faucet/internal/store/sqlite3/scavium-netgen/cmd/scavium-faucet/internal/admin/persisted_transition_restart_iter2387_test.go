package admin

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter2387: cancellation after the fallback dashboard validation must be
// rejected, including when triggered by the persisted reader's clock.
func TestIter2387PersistedDashboardClockCancellation(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "dashboard.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewSQLiteReadAdminService(db).withClock(func() time.Time { cancel(); return time.Now() })
	if _, err := svc.Dashboard(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("dashboard: %v", err)
	}
}

// Iter2388: cancellation between queue's initial check and SQL reads cannot
// turn into a successful response (even with an empty persisted queue).
func TestIter2388PersistedQueueClockCancellation(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "queue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewSQLiteReadAdminService(db).withClock(func() time.Time { cancel(); return time.Now() })
	if _, err := svc.Queue(ctx, 5); !errors.Is(err, context.Canceled) {
		t.Fatalf("queue: %v", err)
	}
}

// Iter2389-2390: real administrative transitions survive a process-style
// database close/reopen and preserve queue/dashboard/audit consistency.
func TestIter2389PersistedAdminTransitionsSurviveReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reopen.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	svc := NewSQLiteReadAdminService(db)
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
	}{{"failed", domain.ClaimStatusFailed}, {"queued", domain.ClaimStatusQueued}, {"confirmed", domain.ClaimStatusConfirmed}} {
		if _, err := db.CreateClaim(ctx, testClaim("iter2389-"+tc.id, tc.status)); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.RetryClaim(ctx, "iter2389-failed", "operator"); err != nil {
		t.Fatal(err)
	}
	if err := svc.CancelClaim(ctx, "iter2389-queued", "operator"); err != nil {
		t.Fatal(err)
	}
	before, err := svc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	queueBefore, err := svc.Queue(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	auditsBefore, err := svc.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storesqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	afterSvc := NewSQLiteReadAdminService(reopened)
	after, err := afterSvc.Dashboard(ctx)
	if err != nil {
		t.Fatal(err)
	}
	queueAfter, err := afterSvc.Queue(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	auditsAfter, err := afterSvc.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before.ClaimCounts, after.ClaimCounts) {
		t.Fatalf("dashboard before=%v after=%v", before.ClaimCounts, after.ClaimCounts)
	}
	if !reflect.DeepEqual(queueBefore.Counts, queueAfter.Counts) || !reflect.DeepEqual(queueBefore.Items, queueAfter.Items) {
		t.Fatalf("queue changed across restart: before=%+v after=%+v", queueBefore, queueAfter)
	}
	if !reflect.DeepEqual(auditsBefore, auditsAfter) {
		t.Fatalf("audit changed across restart: before=%+v after=%+v", auditsBefore, auditsAfter)
	}
	if after.ClaimCounts[string(domain.ClaimStatusQueued)] != 1 || after.ClaimCounts[string(domain.ClaimStatusRejected)] != 1 {
		t.Fatalf("unexpected transitions: %v", after.ClaimCounts)
	}
}
