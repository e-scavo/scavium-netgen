package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// An expiry equal to the current second is already expired. The old owner
// cannot commit after that boundary, even if another worker has not taken over.
func TestCanonicalLease2964ExactExpiryAndStaleRelease(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/lease.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	first, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	if _, err = s.db.ExecContext(ctx, `UPDATE canonical_audit_lease_2948 SET expires_unix=? WHERE id=1`, now); err != nil {
		t.Fatal(err)
	}
	second, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatalf("exact expiry must permit takeover: %v", err)
	}
	if first == second {
		t.Fatal("takeover reused owner")
	}
	if err := s.releaseCanonicalAuditLease2948(first); err == nil || !strings.Contains(err.Error(), "no longer owned") {
		t.Fatalf("stale owner release: %v", err)
	}
	if _, err := s.acquireCanonicalAuditLease2948(ctx); err != ErrCanonicalAuditBusy2948 {
		t.Fatalf("stale release removed current lease: %v", err)
	}
	if err := s.releaseCanonicalAuditLease2948(second); err != nil {
		t.Fatal(err)
	}
}
