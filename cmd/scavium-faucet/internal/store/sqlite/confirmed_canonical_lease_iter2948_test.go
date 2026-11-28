package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum"
)

func TestCanonicalLease2948ExclusiveCrashRecoveryAndCycle(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.acquireCanonicalAuditLease2948(ctx); !errors.Is(err, ErrCanonicalAuditBusy2948) {
		t.Fatalf("expected contention, got %v", err)
	}
	if _, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1); !errors.Is(err, ErrCanonicalAuditBusy2948) {
		t.Fatalf("cycle bypassed lease: %v", err)
	}
	// A stale owner's delayed release must never delete the new owner's lease.
	if _, err := s.db.ExecContext(ctx, `UPDATE canonical_audit_lease_2948 SET expires_unix=0`); err != nil {
		t.Fatal(err)
	}
	second, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil || second == first {
		t.Fatalf("stale takeover: %s %v", second, err)
	}
	if err := s.releaseCanonicalAuditLease2948(first); err == nil {
		t.Fatal("stale owner release must report lost authority")
	}
	if _, err := s.acquireCanonicalAuditLease2948(ctx); !errors.Is(err, ErrCanonicalAuditBusy2948) {
		t.Fatalf("stale release deleted lease: %v", err)
	}
	if err := s.releaseCanonicalAuditLease2948(second); err != nil {
		t.Fatal(err)
	}
	n, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1)
	if err != nil || n != 1 {
		t.Fatalf("leased cycle %d %v", n, err)
	}
	if _, err := s.acquireCanonicalAuditLease2948(ctx); err != nil {
		t.Fatalf("lease not released: %v", err)
	}
}

func TestCanonicalLease2949FailureReleasesAndPreservesCursor(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if n, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: errors.New("RPC offline")}, 1); err == nil || n != 0 {
		t.Fatalf("outage %d %v", n, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM canonical_audit_lease_2948`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("lease after error: %d %v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM canonical_audit_cursor_2942 WHERE claim_id<>''`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("cursor moved on RPC error: %d %v", count, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.RunCanonicalAuditCycleLeased2948(canceled, auditRPC2937{err: ethereum.NotFound}, 1); err == nil {
		t.Fatal("canceled context accepted")
	}
	if n, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
}
