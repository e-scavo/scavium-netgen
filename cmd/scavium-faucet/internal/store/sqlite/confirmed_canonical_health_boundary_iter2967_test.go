package sqlite

import (
	"context"
	"testing"
	"time"
)

// The administrative health view must agree with lease acquisition and
// transaction fencing at the exact expiry second.
func TestCanonical2967HealthLeaseExpiryBoundary(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	owner, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatal(err)
	}
	health, err := s.CanonicalAuditHealth2958(ctx)
	if err != nil || !health.LeaseActive {
		t.Fatalf("expected active lease: %+v %v", health, err)
	}
	now := time.Now().Unix()
	if _, err = s.db.ExecContext(ctx, `UPDATE canonical_audit_lease_2948 SET expires_unix=? WHERE owner=?`, now, owner); err != nil {
		t.Fatal(err)
	}
	health, err = s.CanonicalAuditHealth2958(ctx)
	if err != nil || health.LeaseActive {
		t.Fatalf("expired lease reported active: %+v %v", health, err)
	}
	next, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatalf("expired lease not recoverable: %v", err)
	}
	if next == owner {
		t.Fatal("lease owner reused")
	}
}
