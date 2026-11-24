package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter2165: the release sentinel is not a valid expiry for an owned row.
// A partially corrupted durable authority record must fail closed instead
// of being interpreted as an ordinary expired lease and overwritten.
func TestFence2165RejectsOwnedReleaseSentinel(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	original, err := s.AcquireReconciliationFence(ctx, "sentinel-owner-2165", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='1970-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AcquireReconciliationFence(ctx, "successor-2165", time.Minute); err == nil {
		t.Fatal("acquisition accepted owned release sentinel")
	}
	var owner string
	var generation int64
	if err := s.db.QueryRowContext(ctx, `SELECT owner,generation FROM reconciliation_fence WHERE id=1`).Scan(&owner, &generation); err != nil {
		t.Fatal(err)
	}
	if owner != original.Owner || generation != original.Generation {
		t.Fatalf("corrupt lease was overwritten: owner=%q generation=%d", owner, generation)
	}
}

// Iter2166: a second SQLite connection must also refuse a malformed owned
// lease after reopening; the rejection cannot depend on in-memory state.
func TestFence2166OwnedSentinelRejectedAcrossConnections(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "sentinel-owner-2166", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='1970-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if err := s.validateReconciliationFenceRead321(ctx, *token); err == nil {
		t.Fatal("read accepted malformed lease")
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err == nil {
		t.Fatal("release accepted malformed lease")
	}
	if _, err := s.RenewReconciliationFence(ctx, *token, time.Minute); err == nil {
		t.Fatal("renewal accepted malformed lease")
	}
}
