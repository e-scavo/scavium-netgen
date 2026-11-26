package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
)

// A successful inspection is not a successful operational cycle if its
// coordination lease cannot be released. The administrative health record
// must report the cleanup failure rather than silently counting success.
func TestCanonicalAudit2961LeaseReleaseFailureIsHealthFailure(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_audit_lease_2948 (id INTEGER PRIMARY KEY CHECK(id=1), owner TEXT NOT NULL, expires_unix INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER deny_canonical_release_2961 BEFORE DELETE ON canonical_audit_lease_2948 BEGIN SELECT RAISE(FAIL, 'injected lease release failure'); END`); err != nil {
		t.Fatal(err)
	}
	n, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1)
	if n != 1 || err == nil || !strings.Contains(err.Error(), "injected lease release failure") {
		t.Fatalf("cycle count=%d error=%v", n, err)
	}
	health, err := s.CanonicalAuditHealth2958(ctx)
	if err != nil || health.Successes != 0 || health.Failures != 1 || !health.LeaseActive || !strings.Contains(health.LastError, "release canonical audit lease") {
		t.Fatalf("health=%+v error=%v", health, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER deny_canonical_release_2961`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE canonical_audit_lease_2948 SET expires_unix=0`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil {
		t.Fatalf("recovery: %v", err)
	}
	recovered, err := s.CanonicalAuditHealth2958(ctx)
	if err != nil || recovered.Failures != 1 || recovered.Successes != 1 || recovered.LeaseActive {
		t.Fatalf("recovery=%+v error=%v", recovered, err)
	}
}
