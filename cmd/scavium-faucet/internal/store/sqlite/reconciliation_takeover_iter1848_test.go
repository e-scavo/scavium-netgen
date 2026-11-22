package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// Independent handles must never let an expired predecessor mutate the
// successor's generation, including after an earlier connection wait.
func TestFence1848IndependentHandleRejectsPredecessorAfterTakeover(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	predecessor, err := s.AcquireReconciliationFence(ctx, "old-1848", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "new-1848", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation != predecessor.Generation+1 {
		t.Fatal("generation did not advance")
	}
	if err = s.ReleaseReconciliationFence(ctx, *predecessor); err == nil {
		t.Fatal("stale predecessor released successor")
	}
	if _, err = s.RenewReconciliationFence(ctx, *predecessor, time.Minute); err == nil {
		t.Fatal("stale predecessor renewed successor")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = ValidateReconciliationFenceTx(ctx, tx, *predecessor); err == nil {
		t.Fatal("stale predecessor validated")
	}
	_ = tx.Rollback()
	tx, err = s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = ValidateReconciliationFenceTx(ctx, tx, *successor); err != nil {
		t.Fatal(err)
	}
	_ = tx.Rollback()
}
