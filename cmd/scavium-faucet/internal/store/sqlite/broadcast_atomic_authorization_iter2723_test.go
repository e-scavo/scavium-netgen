package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Iter2723: the durable RPC marker must not be inserted merely because the
// claim/hash columns match. The signed payload and signer metadata are checked
// in the same writer transaction that inserts the marker.
func TestBroadcast2723BeginRejectsCorruptSignedJournalWithoutMarker(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "atomic-begin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 31)
	id := "atomic-begin-2723"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 31, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("corrupt journal authorized durable RPC marker")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("invalid marker persisted: %d", n)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET nonce=31 WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
