package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter2911: the initial barrier inventory is not sufficient when an SQLite
// AFTER UPDATE trigger writes a crash marker during lease acquisition.
func TestFence2911BarrierAppearingDuringAcquireRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	before := fence914Snapshot(t, s)
	_, err := s.db.ExecContext(ctx, `CREATE TRIGGER barrier2911 AFTER UPDATE ON reconciliation_fence BEGIN INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'claim-2911','0x123'); END`)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "owner-2911", time.Minute)
	if err == nil || token != nil || !strings.Contains(err.Error(), "barrier") {
		t.Fatalf("acquisition accepted concurrent barrier: token=%+v err=%v", token, err)
	}
	if after := fence914Snapshot(t, s); after != before {
		t.Fatalf("lease was partially committed: before=%+v after=%+v", before, after)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("barrier trigger was not rolled back: count=%d err=%v", count, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER barrier2911`); err != nil {
		t.Fatal(err)
	}
	token, err = s.AcquireReconciliationFence(ctx, "owner-2911", time.Minute)
	if err != nil {
		t.Fatalf("legitimate acquire after rollback: %v", err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
}
