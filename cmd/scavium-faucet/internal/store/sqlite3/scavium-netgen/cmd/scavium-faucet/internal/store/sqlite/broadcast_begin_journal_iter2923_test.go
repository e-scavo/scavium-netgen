package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestBroadcast2923TriggerMutatedJournalCannotAuthorizeRPC(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "begin-journal.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 29)
	id := "rpc-begin-journal-2923"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 29, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER corrupt_journal_2923 AFTER INSERT ON broadcast_inflight BEGIN UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=new.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("RPC authorized with mutated signed journal")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("marker persisted after failed authorization: %d %v", n, err)
	}
	var nonce int64
	if err = s.db.QueryRowContext(ctx, `SELECT nonce FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&nonce); err != nil || nonce != 29 {
		t.Fatalf("trigger mutation did not roll back: %d %v", nonce, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER corrupt_journal_2923`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
