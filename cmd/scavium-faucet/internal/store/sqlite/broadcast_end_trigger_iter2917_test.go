package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Iter2917-2918: an AFTER DELETE trigger must not trick a broadcaster into
// releasing its OS lock while the durable RPC barrier still exists.
func TestBroadcast2917EndTriggerReinsertionRollsBack(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "rpc-end-trigger.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	hash, raw, sender := signedFixture93(t, 27)
	id := "rpc-end-trigger-2917"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 27, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reinsert_2917 AFTER DELETE ON broadcast_inflight BEGIN INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(old.id,old.claim_id,old.tx_hash); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("trigger reinserted marker but release succeeded")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("marker lost: %d %v", count, err)
	}
	if _, err = other.AcquireReconciliationFence(ctx, "blocked-2917", time.Minute); err == nil {
		t.Fatal("reconciler bypassed active RPC")
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER reinsert_2917`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("marker remains: %d %v", count, err)
	}
	fence, err := other.AcquireReconciliationFence(ctx, "success-2918", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = other.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
}
