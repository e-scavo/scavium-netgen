package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Recovery must not turn a corrupt signed journal into trusted chain evidence.
// The durable marker remains in place in both cases.
func TestBroadcast2701VerifiedSignedRecoveryEvidence(t *testing.T) {
	ctx := context.Background()
	store, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "verified.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	hash, raw, sender := signedFixture93(t, 29)
	id := "rpc-recovery-2701"
	if _, err = store.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = store.PrepareSignedTransaction(ctx, id, hash, raw, 29, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = store.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	evidence, err := store.InspectBroadcastRecovery(ctx)
	if err != nil || !evidence.JournalPending || !evidence.JournalVerified || evidence.JournalChainID != 31337 {
		t.Fatalf("expected verified recovery evidence: %+v %v", evidence, err)
	}
	if _, err = store.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=x'010203' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	evidence, err = store.InspectBroadcastRecovery(ctx)
	if err != nil || !evidence.JournalPending || (evidence.JournalVerified || evidence.JournalChainID != 0) {
		t.Fatalf("corrupt signed payload trusted: %+v %v", evidence, err)
	}
	var markers int
	if err = store.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("marker lost: %d %v", markers, err)
	}
}

func TestBroadcast2702RecoveryRejectsJournalNonceDrift(t *testing.T) {
	ctx := context.Background()
	store, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "nonce.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	hash, raw, sender := signedFixture93(t, 30)
	id := "rpc-recovery-2702"
	if _, err = store.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = store.PrepareSignedTransaction(ctx, id, hash, raw, 30, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = store.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = store.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	evidence, err := store.InspectBroadcastRecovery(ctx)
	if err != nil || evidence.JournalVerified || !evidence.JournalPending {
		t.Fatalf("nonce drift trusted: %+v %v", evidence, err)
	}
}
