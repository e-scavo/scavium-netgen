package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestBroadcast2698RecoveryInspectionIsReadOnly(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recovery.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 18)
	id := "rpc-recovery-2698"
	if _, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = first.PrepareSignedTransaction(ctx, id, hash, raw, 18, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = first.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	// An active RPC owner cannot Close: inspection is deliberately read-only
	// against the live owner. SIGKILL/restart is exercised by process tests.
	if err = first.Close(); err == nil {
		t.Fatal("active RPC broadcast unexpectedly allowed clean Close")
	}
	reopened := first
	evidence, err := reopened.InspectBroadcastRecovery(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if evidence.ClaimID != id || evidence.Hash != hash || !evidence.JournalPending || !evidence.ClaimSending {
		t.Fatalf("unexpected recovery evidence: %+v", evidence)
	}
	if err = reopened.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("inspection removed barrier")
	}
	if _, err = reopened.db.ExecContext(ctx, `UPDATE requests SET status='failed' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	evidence, err = reopened.InspectBroadcastRecovery(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !evidence.JournalPending || evidence.ClaimSending {
		t.Fatalf("status drift not exposed: %+v", evidence)
	}
	if err = reopened.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("inspection authorized rebroadcast")
	}
}

// Iter2699: malformed persisted recovery identities must never be presented
// as chain-verifiable evidence. Keep the marker intact for forensic review.
func TestBroadcast2699RejectsCorruptRecoveryHash(t *testing.T) {
	ctx := context.Background()
	store, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "corrupt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	hash, raw, sender := signedFixture93(t, 19)
	id := "rpc-recovery-2699"
	if _, err = store.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = store.PrepareSignedTransaction(ctx, id, hash, raw, 19, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = store.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = store.db.ExecContext(ctx, `UPDATE broadcast_inflight SET tx_hash='0xinvalid' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err = store.InspectBroadcastRecovery(ctx); err == nil {
		t.Fatal("accepted corrupt RPC recovery hash")
	}
	var count int
	if err = store.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("corrupt marker was silently removed")
	}
}
