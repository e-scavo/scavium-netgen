package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Iter2709: a second Store must never clear the durable marker belonging to
// another Store while that process is still inside SendTransaction.
func TestBroadcast2709NonOwnerCannotEndActiveRPC(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "rpc-owner.db")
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
	hash, raw, sender := signedFixture93(t, 15)
	id := "rpc-owner-2709"
	if _, err = owner.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = owner.PrepareSignedTransaction(ctx, id, hash, raw, 15, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = owner.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = other.EndSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("non-owner ended live RPC window")
	}
	if _, err = other.AcquireReconciliationFence(ctx, "operator-2709", time.Minute); err == nil {
		t.Fatal("non-owner released RPC barrier")
	}
	if err = owner.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	fence, err := other.AcquireReconciliationFence(ctx, "operator-2709", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = other.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
}
