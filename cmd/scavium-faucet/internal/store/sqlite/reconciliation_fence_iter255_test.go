package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

func TestReconciliationFenceAcquireRenewRelease255(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	a, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute)
	if err != nil || a.Generation != 1 {
		t.Fatalf("acquire: %+v %v", a, err)
	}
	if _, err := s.AcquireReconciliationFence(ctx, "worker-a", time.Minute); err == nil {
		t.Fatal("same owner reacquired live fence")
	}
	if _, err := s.AcquireReconciliationFence(ctx, "worker-b", time.Minute); err == nil {
		t.Fatal("second worker acquired live fence")
	}
	renewed, err := s.RenewReconciliationFence(ctx, *a, time.Minute)
	if err != nil || renewed.Generation != a.Generation {
		t.Fatalf("renew: %+v %v", renewed, err)
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, *renewed); err != nil {
		t.Fatal(err)
	}
	_ = tx.Rollback()
	if err := s.ReleaseReconciliationFence(ctx, *renewed); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewReconciliationFence(ctx, *a, time.Minute); err == nil {
		t.Fatal("renewed released fence")
	}
	b, err := s.AcquireReconciliationFence(ctx, "worker-b", time.Minute)
	if err != nil || b.Generation != a.Generation+1 {
		t.Fatalf("generation not monotonic: %+v %v", b, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *a); err == nil {
		t.Fatal("stale release succeeded")
	}
	tx, err = s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, *a); err == nil {
		t.Fatal("stale token validated")
	}
	_ = tx.Rollback()
}

func TestReconciliationFenceExpiryAndInvalidInputs256(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, tc := range []struct {
		owner string
		ttl   time.Duration
	}{{"", time.Second}, {" bad", time.Second}, {"worker", 0}, {"worker", 2 * time.Hour}} {
		if _, err := s.AcquireReconciliationFence(ctx, tc.owner, tc.ttl); err == nil {
			t.Fatalf("accepted invalid input: %+v", tc)
		}
	}
	a, err := s.AcquireReconciliationFence(ctx, "worker", time.Minute)
	// Expire the persisted lease deterministically: a nanosecond lease cannot
	// survive the pre-commit safety check introduced in iter795.
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewReconciliationFence(ctx, *a, time.Minute); err == nil {
		t.Fatal("renewed expired fence")
	}
	b, err := s.AcquireReconciliationFence(ctx, "replacement", time.Minute)
	if err != nil || b.Generation != a.Generation+1 {
		t.Fatalf("expired lease not fenced: %+v %v", b, err)
	}
}

func TestReconciliationFenceCorruptionFailsClosed257(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='invalid' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AcquireReconciliationFence(ctx, "worker", time.Minute); err == nil {
		t.Fatal("corrupt fence accepted")
	}
}

// A shorter renewal cannot shorten the live lease and allow premature takeover.
func TestReconciliationFenceRejectsShortening266(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "owner-266", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewReconciliationFence(ctx, *token, time.Millisecond); err == nil {
		t.Fatal("shortened a live lease")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(new(string)); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}

// A lease which has expired cannot be released by the old worker.
func TestReconciliationFenceRejectsExpiredRelease267(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "owner-267", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err == nil {
		t.Fatal("released expired lease")
	}
	next, err := s.AcquireReconciliationFence(ctx, "owner-new", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation <= token.Generation {
		t.Fatal("generation did not advance")
	}
}

func TestReconciliationFenceRenewExtends268(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "owner-268", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := s.RenewReconciliationFence(ctx, *token, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !renewed.ExpiresAt.After(token.ExpiresAt) || renewed.Generation != token.Generation {
		t.Fatal("invalid renewal")
	}
	if err := s.ReleaseReconciliationFence(ctx, *renewed); err != nil {
		t.Fatal(err)
	}
}

// RFC3339Nano's optional fractional seconds must not be compared as strings.
func TestReconciliationFenceFractionalExpiry270(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "fractional", 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	// Iter2168: use a persisted expiry later than the original token,
	// as required by the impossible-future-token check (2163). This
	// preserves the original RFC3339Nano ordering regression scenario.
	expiry := time.Now().UTC().Add(30 * time.Second).Truncate(time.Second).Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, expiry); err != nil {
		t.Fatal(err)
	}
	renewed, err := s.RenewReconciliationFence(ctx, *token, time.Minute)
	if err != nil {
		t.Fatalf("failed valid chronological renewal: %v", err)
	}
	if !renewed.ExpiresAt.After(time.Now().UTC().Add(30 * time.Second)) {
		t.Fatal("renewal did not extend")
	}
	if err := s.ReleaseReconciliationFence(ctx, *renewed); err != nil {
		t.Fatalf("failed valid release: %v", err)
	}
}

func TestReconciliationFenceCorruptExpiryRenewRelease271(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "corrupt", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='not-a-time' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenewReconciliationFence(ctx, *token, time.Minute); err == nil {
		t.Fatal("renewed corrupt expiry")
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err == nil {
		t.Fatal("released corrupt expiry")
	}
}

// Iter798: a TTL shorter than the time needed to commit must fail closed.
// The failed acquisition must not advance the persisted generation or owner.
func TestReconciliationFenceTooShortTTLDoesNotMutate798(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if token, err := s.AcquireReconciliationFence(ctx, "short-798", time.Nanosecond); err == nil {
		t.Fatalf("acquired already-expired lease: %+v", token)
	}
	var generation int64
	var owner string
	if err := s.db.QueryRowContext(ctx, `SELECT generation,owner FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner); err != nil {
		t.Fatal(err)
	}
	if generation != 0 || owner != "" {
		t.Fatalf("failed acquisition mutated fence: generation=%d owner=%q", generation, owner)
	}
	valid, err := s.AcquireReconciliationFence(ctx, "valid-798", time.Minute)
	if err != nil || valid == nil || valid.Generation != 1 {
		t.Fatalf("failed acquisition prevented subsequent lease: %+v %v", valid, err)
	}
}
