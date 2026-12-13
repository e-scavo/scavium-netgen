package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Iter2710: Store.Close must not drop the kernel ownership lock while an
// outbound RPC can still be running. Another Store cannot recover the marker.
func TestBroadcast2710CloseCannotAbandonLiveRPC(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "close-rpc.db")
	owner, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	hash, raw, sender := signedFixture93(t, 16)
	id := "rpc-close-2710"
	if _, err = owner.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = owner.PrepareSignedTransaction(ctx, id, hash, raw, 16, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = owner.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = owner.Close(); err == nil {
		t.Fatal("closed Store during live RPC")
	}
	if _, err = other.AcquireReconciliationFence(ctx, "close-2710", time.Minute); err == nil {
		t.Fatal("reconciliation acquired live RPC marker after Close")
	}
	if err = owner.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = owner.Close(); err != nil {
		t.Fatal(err)
	}
	fence, err := other.AcquireReconciliationFence(ctx, "close-2710", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = other.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
}
