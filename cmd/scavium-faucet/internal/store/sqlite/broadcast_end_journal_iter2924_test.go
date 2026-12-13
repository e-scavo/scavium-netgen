package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestBroadcast2924TriggerMutatedJournalCannotReleaseRPC(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "end-journal.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 30)
	id := "rpc-end-journal-2924"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 30, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER corrupt_release_2924 AFTER DELETE ON broadcast_inflight BEGIN UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=old.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("RPC marker released with mutated signed journal")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("RPC marker lost: %d %v", n, err)
	}
	var nonce int64
	if err = s.db.QueryRowContext(ctx, `SELECT nonce FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&nonce); err != nil || nonce != 30 {
		t.Fatalf("journal mutation committed: %d %v", nonce, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER corrupt_release_2924`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
