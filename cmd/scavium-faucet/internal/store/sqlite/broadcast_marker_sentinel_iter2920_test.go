package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Iter2920: a trigger that moves the marker away from the sentinel must
// never authorize a signed RPC, even when the remaining row has the right hash.
func TestBroadcast2920RelocatedSentinelRejectsRPC(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "sentinel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 28)
	id := "rpc-sentinel-2920"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 28, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER move_marker_2920 AFTER INSERT ON broadcast_inflight BEGIN UPDATE broadcast_inflight SET id=2 WHERE id=NEW.id; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("RPC began after sentinel was moved")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("rollback did not remove marker: %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER move_marker_2920`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AcquireReconciliationFence(ctx, "sentinel-blocked", time.Minute); err == nil {
		t.Fatal("reconciler entered RPC window")
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
