package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestFence2912BarrierAppearingDuringRenewalRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	original, err := s.AcquireReconciliationFence(ctx, "owner-2912", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	before := fence914Snapshot(t, s)
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER barrier2912 AFTER UPDATE OF expires_at ON reconciliation_fence WHEN NEW.owner != '' BEGIN INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'claim-2912','0x123'); END`)
	if err != nil {
		t.Fatal(err)
	}
	renewed, err := s.RenewReconciliationFence(ctx, *original, 2*time.Minute)
	if err == nil || renewed != nil || !strings.Contains(err.Error(), "barrier") {
		t.Fatalf("renewal accepted RPC barrier: renewed=%+v err=%v", renewed, err)
	}
	if after := fence914Snapshot(t, s); after != before {
		t.Fatalf("renewal partially committed: before=%+v after=%+v", before, after)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("trigger marker persisted: count=%d err=%v", count, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER barrier2912`); err != nil {
		t.Fatal(err)
	}
	renewed, err = s.RenewReconciliationFence(ctx, *original, 2*time.Minute)
	if err != nil {
		t.Fatalf("legitimate renewal after rollback: %v", err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *renewed); err != nil {
		t.Fatal(err)
	}
}
