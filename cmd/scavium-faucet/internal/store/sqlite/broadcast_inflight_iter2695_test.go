package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestBroadcast2695DurableBarrierAcrossConnections(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "rpc-window.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	hash, raw, sender := signedFixture93(t, 12)
	id := "rpc-window-2695"
	if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, id, hash, raw, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := first.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := second.AcquireReconciliationFence(ctx, "operator-2695", time.Minute); err == nil {
		t.Fatal("reconciliation acquired fence during durable RPC window")
	}
	if err := second.EndSignedBroadcast(ctx, id+"-wrong", hash); err == nil {
		t.Fatal("wrong identity released RPC window")
	}
	if _, err := second.AcquireReconciliationFence(ctx, "operator-2695", time.Minute); err == nil {
		t.Fatal("wrong release removed RPC barrier")
	}
	if err := first.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	fence, err := second.AcquireReconciliationFence(ctx, "operator-2695", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("RPC began while reconciliation owned fence")
	}
	if err := second.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
}

// Iter2697: process death does not remove the barrier, even after reopening.
// Recovery requires explicit, independently verified handling; an arbitrary
// TTL would permit a second writer to race a still-accepted RPC.
func TestBroadcast2697RestartPreservesUncertainRPCBarrier(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "rpc-crash.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 13)
	id := "rpc-crash-2697"
	if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, id, hash, raw, 13, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := first.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	// A live RPC window cannot be closed cleanly. Process death is covered
	// separately by the SIGKILL subprocess regression; here a second
	// connection must observe the durable barrier while the owner is alive.
	if err := first.Close(); err == nil {
		t.Fatal("clean close bypassed active signed RPC broadcast")
	}
	defer func() {
		if err := first.EndSignedBroadcast(ctx, id, hash); err != nil {
			t.Error(err)
		}
		if err := first.Close(); err != nil {
			t.Error(err)
		}
	}()
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err := reopened.AcquireReconciliationFence(ctx, "operator-after-crash-2697", time.Minute); err == nil {
		t.Fatal("restarted reconciler bypassed uncertain RPC barrier")
	}
	if err := reopened.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("restarted sender duplicated in-flight marker")
	}
}
