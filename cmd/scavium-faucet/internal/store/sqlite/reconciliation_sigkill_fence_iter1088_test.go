package sqlite

import (
	"context"
	"testing"
	"time"
)

// Iter1088 checks that the old process' durable lease cannot be reused after
// a SIGKILL and a successor election, including after the terminal commit.
func TestFence1088SIGKILLStaleLeaseCannotResolve(t *testing.T) {
	path, id := setupKilledWriter1085(t)
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	var oldOwner string
	var oldGeneration int64
	if err = first.db.QueryRowContext(ctx, `SELECT owner, generation FROM reconciliation_fence WHERE id=1`).Scan(&oldOwner, &oldGeneration); err != nil {
		t.Fatal(err)
	}
	if oldOwner != "killed-writer-1085" {
		t.Fatalf("unexpected owner %q", oldOwner)
	}
	if _, err = second.AcquireReconciliationFence(ctx, "premature-1088", time.Minute); err == nil {
		t.Fatal("lease stolen before expiry")
	}
	if _, err = first.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	winner, err := second.AcquireReconciliationFence(ctx, "winner-1088", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if winner.Generation <= oldGeneration {
		t.Fatalf("fence generation did not advance: old=%d new=%d", oldGeneration, winner.Generation)
	}
	if _, err = first.AcquireReconciliationFence(ctx, "late-1088", time.Minute); err == nil {
		t.Fatal("old process regained active lease")
	}
	resolveAfterKill1085(t, second, id, *winner)
	assertSingleConfirmation1076(t, first, id)
}
