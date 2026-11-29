package admin

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter4009: a durable administrative cancellation must be rejected as
// not retryable (not misreported as missing), without changing audit history.
func TestIter4009CancelledRetryReasonParity(t *testing.T) {
	ctx := context.Background()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "rejected-retry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	memory := NewInMemoryAdminService()
	persistent := NewSQLiteReadAdminService(db)
	for _, tc := range []struct {
		id, reason string
		allowed    bool
	}{
		{"cancelled", "cancelled by admin", false},
		{"policy", "policy rejected", true},
		{"queued", "cancelled by admin ", false},
	} {
		t.Run(tc.id, func(t *testing.T) {
			c := testClaim("iter4009-"+tc.id, domain.ClaimStatusRejected)
			c.Reason = tc.reason
			memory.AddClaim(c)
			if _, err := db.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			for _, svc := range []struct {
				name  string
				retry func(context.Context, string, string) error
			}{
				{"memory", memory.RetryClaim}, {"sqlite", persistent.RetryClaim},
			} {
				err := svc.retry(ctx, c.ID, "operator")
				if tc.allowed && err != nil {
					t.Fatalf("%s: expected success, got %v", svc.name, err)
				}
				if !tc.allowed && !errors.Is(err, ErrNotRetryable) {
					t.Fatalf("%s: expected ErrNotRetryable, got %v", svc.name, err)
				}
			}
		})
	}
	audits, err := persistent.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, a := range audits {
		if a.Action == "retry_claim" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("retry audits=%d, want 1", count)
	}
}
