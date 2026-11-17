package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"
)

// These checks exercise production APIs, not a mock fence implementation.
func TestFence914RejectsMalformedOwnerWithoutChangingDurableLease(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	before := fence914Snapshot(t, s)
	bad := []string{string([]byte{0xff}), "owner\x00suffix", "owner\n", " owner", "owner ", strings.Repeat("x", 257)}
	for _, owner := range bad {
		if tok, err := s.AcquireReconciliationFence(ctx, owner, time.Second); err == nil || tok != nil {
			t.Fatalf("invalid owner %q acquired lease: %v", owner, err)
		}
		if after := fence914Snapshot(t, s); after != before {
			t.Fatalf("invalid owner %q changed lease: before=%+v after=%+v", owner, before, after)
		}
	}
	good, err := s.AcquireReconciliationFence(ctx, "valid-914", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range bad {
		forged := *good
		forged.Owner = owner
		if _, err := s.RenewReconciliationFence(ctx, forged, 3*time.Second); err == nil {
			t.Fatalf("invalid renewal owner %q accepted", owner)
		}
		if err := s.ReleaseReconciliationFence(ctx, forged); err == nil {
			t.Fatalf("invalid release owner %q accepted", owner)
		}
		tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
		if err != nil {
			t.Fatal(err)
		}
		err = ValidateReconciliationFenceTx(ctx, tx, forged)
		_ = tx.Rollback()
		if err == nil {
			t.Fatalf("invalid validation owner %q accepted", owner)
		}
	}
	if err := s.ReleaseReconciliationFence(ctx, *good); err != nil {
		t.Fatal(err)
	}
}

type fence914Row struct {
	generation    int64
	owner, expiry string
}

func fence914Snapshot(t *testing.T, s *Store) fence914Row {
	t.Helper()
	var r fence914Row
	if err := s.db.QueryRowContext(context.Background(), `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&r.generation, &r.owner, &r.expiry); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestFence914CancelledContextCannotAcquireRenewOrRelease(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if tok, err := s.AcquireReconciliationFence(cancelled, "cancelled-914", time.Second); tok != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled acquisition: %v %v", tok, err)
	}
	initial := fence914Snapshot(t, s)
	live, err := s.AcquireReconciliationFence(context.Background(), "live-914", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	held := fence914Snapshot(t, s)
	if _, err := s.RenewReconciliationFence(cancelled, *live, 3*time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled renewal: %v", err)
	}
	if err := s.ReleaseReconciliationFence(cancelled, *live); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled release: %v", err)
	}
	if got := fence914Snapshot(t, s); got != held {
		t.Fatalf("cancelled operations mutated lease: %+v %+v", held, got)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *live); err != nil {
		t.Fatal(err)
	}
	if got := fence914Snapshot(t, s); got.generation != initial.generation+1 || got.owner != "" {
		t.Fatalf("unexpected released lease: %+v", got)
	}
}

func TestFence914MalformedPersistentOwnerFailsClosedAcrossReopen(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner=?,expires_at=? WHERE id=1`, string([]byte{0xff}), time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	before := fence914Snapshot(t, s)
	if tok, err := s.AcquireReconciliationFence(ctx, "recovery-914", time.Second); tok != nil || err == nil {
		t.Fatalf("corrupt persisted owner accepted: %v %v", tok, err)
	}
	if after := fence914Snapshot(t, s); after != before {
		t.Fatalf("corrupt owner was overwritten: %+v", after)
	}
}

func TestFence914OldGenerationCannotMutateSuccessor(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	first, err := s.AcquireReconciliationFence(ctx, "same-owner-914", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err != nil {
		t.Fatal(err)
	}
	second, err := s.AcquireReconciliationFence(ctx, "same-owner-914", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if second.Generation <= first.Generation {
		t.Fatalf("generation not advanced: %d %d", first.Generation, second.Generation)
	}
	before := fence914Snapshot(t, s)
	if _, err := s.RenewReconciliationFence(ctx, *first, 3*time.Second); err == nil {
		t.Fatal("stale token renewed successor")
	}
	if err := s.ReleaseReconciliationFence(ctx, *first); err == nil {
		t.Fatal("stale token released successor")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	checkErr := ValidateReconciliationFenceTx(ctx, tx, *first)
	_ = tx.Rollback()
	if checkErr == nil {
		t.Fatal("stale token validated")
	}
	if after := fence914Snapshot(t, s); after != before {
		t.Fatalf("stale token mutated successor: %+v %+v", before, after)
	}
	if err := s.ReleaseReconciliationFence(ctx, *second); err != nil {
		t.Fatal(err)
	}
}
