package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Iter2804: a direct operator must not bypass the startup/worker RPC barrier
// recovery protocol. This tests the production renewing reconciler rather
// than only the app wiring, using a durable marker across a SQLite reopen.
func TestRecovery2804DirectOperatorCannotReconcileDuringBroadcast(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recovery.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 2804)
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (? ,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "barrier-2804", sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "barrier-2804", hash, raw, 2804, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, "barrier-2804", hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	if err = restarted.inspectRecoveryPreflightInventory424(ctx); err == nil || !strings.Contains(err.Error(), "broadcast barrier") {
		t.Fatalf("preflight should reject barrier: %v", err)
	}
	has, err := restarted.HasDurableBroadcastBarrier2770(ctx)
	if err != nil || !has {
		t.Fatalf("marker lost: %v %v", has, err)
	}
	// Even a caller of the direct public renewing API cannot reach RPC.
	_, err = restarted.ReconcileConfirmedSignedTransactionsRenewing348(ctx, &reconciliationRPC86{chainID: 31337}, 3, "operator-2804", time.Second, 1)
	if err == nil || !strings.Contains(err.Error(), "RPC in-flight barrier") {
		t.Fatalf("direct operator bypass: %v", err)
	}
	has, err = restarted.HasDurableBroadcastBarrier2770(ctx)
	if err != nil || !has {
		t.Fatalf("marker changed: %v %v", has, err)
	}
}

// Iter2805: a corrupt durable marker must not be treated as an absent barrier.
func TestRecovery2805CorruptBarrierBlocksDirectInventory(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "corrupt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES (1,'corrupt-2805','0x123')`); err != nil {
		t.Fatal(err)
	}
	if err = s.inspectRecoveryPreflightInventory424(ctx); err == nil || !strings.Contains(err.Error(), "corrupt startup RPC barrier") {
		t.Fatalf("corrupt marker accepted: %v", err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("corrupt marker deleted: %d %v", count, err)
	}
}

// Iter2806: a clean inventory must remain eligible for normal recovery.
func TestRecovery2806EmptyInventoryStillAllowed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "clean.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for i := 0; i < 3; i++ {
		if err = s.inspectRecoveryPreflightInventory424(ctx); err != nil {
			t.Fatalf("clean preflight %d: %v", i, err)
		}
	}
}
