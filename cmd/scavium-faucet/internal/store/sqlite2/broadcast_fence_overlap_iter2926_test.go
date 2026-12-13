package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestBroadcast2925ActiveFenceBlocksSubmission(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "rpc-fence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 35)
	id := "rpc-fence-2925"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 35, sender, 31337); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "reconciler-2925", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("RPC overlapped live reconciliation")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("marker %d %v", n, err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
func TestBroadcast2926TriggerCannotCreateOverlappingFence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "rpc-trigger-fence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 36)
	id := "rpc-fence-2926"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 36, sender, 31337); err != nil {
		t.Fatal(err)
	}
	expiry := time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano)
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER overlap_2926 AFTER INSERT ON broadcast_inflight BEGIN UPDATE reconciliation_fence SET generation=generation+1,owner='trigger-2926',expires_at='`+expiry+`' WHERE id=1; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("RPC overlapped trigger-created lease")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("marker %d %v", n, err)
	}
	var owner string
	if err = s.db.QueryRowContext(ctx, `SELECT owner FROM reconciliation_fence WHERE id=1`).Scan(&owner); err != nil || owner != "" {
		t.Fatalf("lease mutation persisted %q %v", owner, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER overlap_2926`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
