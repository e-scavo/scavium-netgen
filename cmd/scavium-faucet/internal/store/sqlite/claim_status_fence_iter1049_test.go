package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaimStatus1049RejectsUnsafeTransitionsAndFences(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	claim := testClaim("claim-1049")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	for _, status := range []domain.ClaimStatus{domain.ClaimStatusSending, domain.ClaimStatusConfirmed, domain.ClaimStatusQueued} {
		if _, err := s.UpdateClaimStatus(ctx, claim.ID, status, "unsafe"); err == nil {
			t.Fatalf("accepted transition to %s", status)
		}
	}
	token, err := s.AcquireReconciliationFence(ctx, "status-1049", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateClaimStatus(ctx, claim.ID, domain.ClaimStatusRejected, "blocked"); err == nil {
		t.Fatal("rejection bypassed reconciliation fence")
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued || got.Reason != "" {
		t.Fatalf("mutated under fence: %+v", got)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	updated, err := s.UpdateClaimStatus(ctx, claim.ID, domain.ClaimStatusRejected, "reviewed")
	if err != nil || updated.Status != domain.ClaimStatusRejected || updated.Reason != "reviewed" {
		t.Fatalf("safe rejection: %+v %v", updated, err)
	}
	if _, err := s.UpdateClaimStatus(ctx, claim.ID, domain.ClaimStatusRejected, "again"); err == nil {
		t.Fatal("rewrote terminal claim")
	}
	if _, err := s.UpdateClaimStatus(ctx, "missing-1049", domain.ClaimStatusRejected, "no"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing claim: %v", err)
	}
}

func TestClaimStatus1049GuardsAndSending(t *testing.T) {
	ctx := context.Background()
	var absent *Store
	if _, err := absent.UpdateClaimStatus(ctx, "x", domain.ClaimStatusRejected, ""); err == nil {
		t.Fatal("nil store")
	}
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.UpdateClaimStatus(nil, "x", domain.ClaimStatusRejected, ""); err == nil {
		t.Fatal("nil context")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.UpdateClaimStatus(canceled, "x", domain.ClaimStatusRejected, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	claim := testClaim("sending-1049")
	claim.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateClaimStatus(ctx, claim.ID, domain.ClaimStatusRejected, "unsafe"); err == nil {
		t.Fatal("sending claim rejected")
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != domain.ClaimStatusSending {
		t.Fatalf("sending state changed: %+v %v", got, err)
	}
}

func TestClaimStatus1049CrossHandleFenceAndCorruption(t *testing.T) {
	ctx := context.Background()
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	claim := testClaim("cross-handle-1049")
	if _, err := first.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	token, err := first.AcquireReconciliationFence(ctx, "cross-1049", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := second.UpdateClaimStatus(ctx, claim.ID, domain.ClaimStatusRejected, "cross"); err == nil {
		t.Fatal("other connection bypassed fence")
	}
	if err := first.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='not-a-time' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := second.UpdateClaimStatus(ctx, claim.ID, domain.ClaimStatusRejected, "corrupt"); err == nil {
		t.Fatal("corrupt fence bypassed")
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='1970-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := second.UpdateClaimStatus(ctx, claim.ID, domain.ClaimStatusRejected, "safe"); err != nil {
		t.Fatalf("valid cross-handle rejection: %v", err)
	}
}
