package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"strings"
	"testing"
)

func TestCanonicalLease2950StaleOwnerCannotCommit(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	old, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE canonical_audit_lease_2948 SET expires_unix=0`); err != nil {
		t.Fatal(err)
	}
	current, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatal(err)
	}
	stale := context.WithValue(ctx, canonicalLeaseOwnerContext2950{}, old)
	if n, err := s.RunCanonicalAuditCycle2942(stale, auditRPC2937{err: ethereum.NotFound}, 1); err == nil || n != 0 || !strings.Contains(err.Error(), "ownership lost") {
		t.Fatalf("stale writer accepted: %d %v", n, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM canonical_audit_cursor_2942 WHERE claim_id<>''`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("stale cursor: %d %v", n, err)
	}
	if err := s.releaseCanonicalAuditLease2948(current); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil || n != 1 {
		t.Fatalf("new owner cannot commit: %d %v", n, err)
	}
}
