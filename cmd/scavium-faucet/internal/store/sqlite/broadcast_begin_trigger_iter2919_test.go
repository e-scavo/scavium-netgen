package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestBroadcast2919BeginTriggerCannotEraseDurableBarrier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "begin-trigger.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 28)
	id := "rpc-begin-trigger-2919"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 28, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER erase_2919 AFTER INSERT ON broadcast_inflight BEGIN DELETE FROM broadcast_inflight WHERE id=new.id; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("RPC began without durable marker")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected marker: %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER erase_2919`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AcquireReconciliationFence(ctx, "blocked-2919", time.Minute); err == nil {
		t.Fatal("reconciler acquired during RPC")
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
