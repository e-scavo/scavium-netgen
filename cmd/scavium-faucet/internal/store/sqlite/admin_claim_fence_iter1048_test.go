package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdminClaimFence1048BlocksBothTransitionsAndResumes(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
	}{
		{"admin-fence-1048-failed", domain.ClaimStatusFailed},
		{"admin-fence-1048-queued", domain.ClaimStatusQueued},
	} {
		c := testClaim(tc.id)
		c.Status = tc.status
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	lease, err := s.AcquireReconciliationFence(ctx, "admin-1048", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := s.AdminRetryClaim(ctx, "admin-fence-1048-failed"); changed || !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("retry bypassed fence: %v %v", changed, err)
	}
	if changed, err := s.AdminCancelClaim(ctx, "admin-fence-1048-queued", "custom"); changed || !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("cancel bypassed fence: %v %v", changed, err)
	}
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
	}{
		{"admin-fence-1048-failed", domain.ClaimStatusFailed},
		{"admin-fence-1048-queued", domain.ClaimStatusQueued},
	} {
		got, err := s.GetClaim(ctx, tc.id)
		if err != nil || got.Status != tc.status {
			t.Fatalf("changed under fence: %+v %v", got, err)
		}
	}
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	if changed, err := s.AdminRetryClaim(ctx, "admin-fence-1048-failed"); err != nil || !changed {
		t.Fatalf("retry after release: %v %v", changed, err)
	}
	if changed, err := s.AdminCancelClaim(ctx, "admin-fence-1048-queued", "custom"); err != nil || !changed {
		t.Fatalf("cancel after release: %v %v", changed, err)
	}
}

func TestAdminClaimFence1048RejectsCorruptFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
	}{
		{"admin-corrupt-1048-failed", domain.ClaimStatusFailed},
		{"admin-corrupt-1048-queued", domain.ClaimStatusQueued},
	} {
		c := testClaim(tc.id)
		c.Status = tc.status
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='invalid' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if changed, err := s.AdminRetryClaim(ctx, "admin-corrupt-1048-failed"); changed || err == nil {
		t.Fatalf("corrupt fence allowed retry: %v %v", changed, err)
	}
	if changed, err := s.AdminCancelClaim(ctx, "admin-corrupt-1048-queued", ""); changed || err == nil {
		t.Fatalf("corrupt fence allowed cancel: %v %v", changed, err)
	}
}

func TestAdminAuditedClaimFence1048BlocksWithoutAuditAndResumes(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
	}{
		{"admin-audited-1048-failed", domain.ClaimStatusFailed},
		{"admin-audited-1048-queued", domain.ClaimStatusQueued},
	} {
		c := testClaim(tc.id)
		c.Status = tc.status
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	lease, err := s.AcquireReconciliationFence(ctx, "admin-audited-1048", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := s.AdminRetryClaimWithAudit(ctx, "admin-audited-1048-failed", "operator"); changed || !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("audited retry bypassed fence: %v %v", changed, err)
	}
	if changed, err := s.AdminCancelClaimWithAudit(ctx, "admin-audited-1048-queued", "operator"); changed || !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("audited cancel bypassed fence: %v %v", changed, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target IN (?, ?)`, "admin-audited-1048-failed", "admin-audited-1048-queued").Scan(&n); err != nil || n != 0 {
		t.Fatalf("audit leaked under fence: %d %v", n, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *lease); err != nil {
		t.Fatal(err)
	}
	if changed, err := s.AdminRetryClaimWithAudit(ctx, "admin-audited-1048-failed", "operator"); err != nil || !changed {
		t.Fatalf("audited retry after release: %v %v", changed, err)
	}
	if changed, err := s.AdminCancelClaimWithAudit(ctx, "admin-audited-1048-queued", "operator"); err != nil || !changed {
		t.Fatalf("audited cancel after release: %v %v", changed, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target IN (?, ?)`, "admin-audited-1048-failed", "admin-audited-1048-queued").Scan(&n); err != nil || n != 2 {
		t.Fatalf("audit after release: %d %v", n, err)
	}
}
