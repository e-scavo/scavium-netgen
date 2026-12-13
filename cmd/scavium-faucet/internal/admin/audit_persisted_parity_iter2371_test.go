package admin

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2371-2374: exercise the durable admin audit reader with real SQLite
// writes, not a mock, and compare chronological ring semantics on the same
// monotonically timestamped input. A zero/negative limit is intentionally
// different: SQLite defaults to 100 while the in-memory ring returns empty.
func TestAdmin2371PersistedAuditChronologicalPages(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "audit-parity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mem := NewInMemoryAdminService()
	sqlSvc := NewSQLiteReadAdminService(db)
	base := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 12; i++ {
		e := AuditEntry{Action: "update", Actor: "operator", Target: "faucet", Detail: string(rune('a' + i)), CreatedAt: base.Add(time.Duration(i) * time.Second).Format(time.RFC3339Nano)}
		mem.auditLog.Append(e)
		if err := db.AppendAdminAudit(ctx, domain.AdminAuditEntry(e)); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []int{1, 2, 5, 12, 13, math.MaxInt} {
		got, err := sqlSvc.RecentAuditLog(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		want, err := mem.RecentAuditLog(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("limit %d persisted=%v memory=%v", n, got, want)
		}
	}
}

// Iter2372/2375: the service now shares SQLite default 100; direct
// AuditLog.Recent retains its historical non-positive behavior.
func TestAdmin2372AuditNonPositiveLimitContracts(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "audit-default.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mem := NewInMemoryAdminService()
	sqlSvc := NewSQLiteReadAdminService(db)
	e := AuditEntry{Action: "update", Actor: "operator", Target: "faucet", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	mem.auditLog.Append(e)
	if err := db.AppendAdminAudit(ctx, domain.AdminAuditEntry(e)); err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{0, -1} {
		a, err := mem.RecentAuditLog(ctx, limit)
		if err != nil {
			t.Fatal(err)
		}
		b, err := sqlSvc.RecentAuditLog(ctx, limit)
		if err != nil {
			t.Fatal(err)
		}
		if len(a) != 1 || len(b) != 1 {
			t.Fatalf("limit %d memory=%d sqlite=%d", limit, len(a), len(b))
		}
	}
}

// Iter2373: a canceled context cannot be used to retrieve durable evidence.
func TestAdmin2373PersistedAuditCancellation(t *testing.T) {
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "audit-cancel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.RecentAuditLog(ctx, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := svc.RecentAuditLog(nil, 10); err == nil {
		t.Fatal("nil context accepted")
	}
}

// Iter2374: repeated paginated audit reads do not mutate persisted evidence.
func TestAdmin2374AuditReadOnlyRepeated(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "audit-repeat.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc := NewSQLiteReadAdminService(db)
	e := domain.AdminAuditEntry{Action: "update", Actor: "operator", Target: "faucet", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	if err := db.AppendAdminAudit(ctx, e); err != nil {
		t.Fatal(err)
	}
	first, err := svc.RecentAuditLog(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		got, err := svc.RecentAuditLog(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(first, got) {
			t.Fatalf("read %d changed", i)
		}
	}
}

// Iter2376: default page is the newest 100 entries in chronological order,
// including when the durable reader has more history than its in-memory ring.
func TestAdmin2376AuditDefaultPageBoundary(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "audit-page.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mem := NewInMemoryAdminService()
	sqlSvc := NewSQLiteReadAdminService(db)
	base := time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 105; i++ {
		e := AuditEntry{Action: "update", Actor: "operator", Target: "faucet", Detail: fmt.Sprintf("%03d", i), CreatedAt: base.Add(time.Duration(i) * time.Second).Format(time.RFC3339Nano)}
		mem.auditLog.Append(e)
		if err := db.AppendAdminAudit(ctx, domain.AdminAuditEntry(e)); err != nil {
			t.Fatal(err)
		}
	}
	for _, limit := range []int{0, -1, 100, math.MaxInt} {
		a, err := mem.RecentAuditLog(ctx, limit)
		if err != nil {
			t.Fatal(err)
		}
		b, err := sqlSvc.RecentAuditLog(ctx, limit)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("limit=%d memory=%d sqlite=%d", limit, len(a), len(b))
		}
		expected := 105
		if limit <= 100 {
			expected = 100
		}
		if len(a) != expected {
			t.Fatalf("limit=%d length=%d want=%d", limit, len(a), expected)
		}
		if limit <= 100 && (a[0].Detail != "005" || a[len(a)-1].Detail != "104") {
			t.Fatalf("wrong page boundaries limit=%d", limit)
		}
	}
}

// Iter2377: a canceled request must never be masked by the defaulting path.
func TestAdmin2377AuditDefaultCanceled(t *testing.T) {
	mem := NewInMemoryAdminService()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, limit := range []int{-1, 0, 100, math.MaxInt} {
		if _, err := mem.RecentAuditLog(ctx, limit); !errors.Is(err, context.Canceled) {
			t.Fatalf("limit=%d err=%v", limit, err)
		}
	}
}
