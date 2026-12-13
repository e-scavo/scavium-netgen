package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter2383-2386: exercise the real audited SQLite transition, not a mock.
func TestIter2383CancelEligibilityAndScheduleParity(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "admin-transitions.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mem := NewInMemoryAdminService()
	sql := NewSQLiteReadAdminService(db)
	cases := []struct {
		id       string
		status   domain.ClaimStatus
		eligible bool
	}{
		{"received", domain.ClaimStatusReceived, true},
		{"validated", domain.ClaimStatusValidated, true},
		{"queued", domain.ClaimStatusQueued, true},
		{"failed", domain.ClaimStatusFailed, true},
		{"paused", domain.ClaimStatusPaused, true},
		{"rejected", domain.ClaimStatusRejected, false},
		{"sending", domain.ClaimStatusSending, false},
		{"sent", domain.ClaimStatusSent, false},
		{"confirmed", domain.ClaimStatusConfirmed, false},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			c := testClaim("iter2383-"+tc.id, tc.status)
			future := time.Now().Add(time.Hour)
			c.NextAttemptAt = &future
			mem.AddClaim(c)
			if _, err := db.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			e1 := mem.CancelClaim(ctx, c.ID, "operator")
			e2 := sql.CancelClaim(ctx, c.ID, "operator")
			if (e1 == nil) != tc.eligible || (e2 == nil) != tc.eligible {
				t.Fatalf("eligible=%v memory=%v sqlite=%v", tc.eligible, e1, e2)
			}
			if !tc.eligible && (!errors.Is(e1, ErrNotCancellable) || !errors.Is(e2, ErrNotCancellable)) {
				t.Fatalf("error parity memory=%v sqlite=%v", e1, e2)
			}
			m, _, err := mem.GetClaim(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			d, _, err := sql.GetClaim(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if m.Status != d.Status || m.Reason != d.Reason {
				t.Fatalf("memory=%+v sqlite=%+v", m, d)
			}
			if tc.eligible && m.NextAttemptAt != nil {
				t.Fatalf("cancel retained schedule: %+v", m)
			}
		})
	}
}

// Iter2386: compare audited retry transitions and a rejected retry after a
// persisted cancellation. The durable audit must contain one row per success.
func TestIter2386PersistedRetryAndCancellationAudit(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "retry-audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mem := NewInMemoryAdminService()
	sql := NewSQLiteReadAdminService(db)
	cases := []struct {
		id       string
		status   domain.ClaimStatus
		reason   string
		canRetry bool
	}{
		{"failed", domain.ClaimStatusFailed, "transient", true},
		{"policy", domain.ClaimStatusRejected, "policy", true},
		{"cancelled", domain.ClaimStatusRejected, "cancelled by admin", false},
		{"queued", domain.ClaimStatusQueued, "", false},
	}
	successful := 0
	for _, tc := range cases {
		c := testClaim("iter2386-"+tc.id, tc.status)
		c.Reason = tc.reason
		mem.AddClaim(c)
		if _, err := db.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		e1 := mem.RetryClaim(ctx, c.ID, "operator")
		e2 := sql.RetryClaim(ctx, c.ID, "operator")
		if (e1 == nil) != tc.canRetry || (e2 == nil) != tc.canRetry {
			t.Fatalf("%s retry memory=%v sqlite=%v", tc.id, e1, e2)
		}
		if tc.canRetry {
			successful++
		}
		m, _, err := mem.GetClaim(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		d, _, err := sql.GetClaim(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if m.Status != d.Status || m.Reason != d.Reason {
			t.Fatalf("%s memory=%+v sqlite=%+v", tc.id, m, d)
		}
	}
	audits, err := sql.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, a := range audits {
		if a.Action == "retry_claim" {
			count++
		}
	}
	if count != successful {
		t.Fatalf("retry audit entries=%d successful=%d", count, successful)
	}
}
