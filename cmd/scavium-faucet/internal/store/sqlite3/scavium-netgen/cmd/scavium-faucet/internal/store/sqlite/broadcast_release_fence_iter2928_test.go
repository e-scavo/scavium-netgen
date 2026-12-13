package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestBroadcast2927RejectsExistingLeaseDuringRelease(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "close-fence.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 47)
	id := "close-fence-2927"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 47, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	expiry := time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano)
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation+1,owner='interloper-2927',expires_at=? WHERE id=1`, expiry); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("released RPC despite active lease")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("barrier lost: %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='',expires_at='1970-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
func TestBroadcast2928TriggerCannotCreateLeaseDuringRelease(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "close-trigger.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 48)
	id := "close-trigger-2928"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 48, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	expiry := time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano)
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER close_overlap_2928 AFTER DELETE ON broadcast_inflight BEGIN UPDATE reconciliation_fence SET generation=generation+1,owner='trigger-2928',expires_at='`+expiry+`' WHERE id=1; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("released RPC despite trigger lease")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("barrier lost: %d %v", n, err)
	}
	var owner string
	if err = s.db.QueryRowContext(ctx, `SELECT owner FROM reconciliation_fence WHERE id=1`).Scan(&owner); err != nil || owner != "" {
		t.Fatalf("trigger lease persisted: %q %v", owner, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER close_overlap_2928`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
