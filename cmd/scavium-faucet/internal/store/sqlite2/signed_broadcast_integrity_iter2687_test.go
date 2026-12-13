package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Iter2687-2688: a hash lookup is not proof that the signed bytes still
// authorize that hash, nor that the reservation is still eligible for send.
func TestSignedBroadcast2687PayloadAnd2688Lifecycle(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "broadcast.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 18)
	const id = "broadcast-2687"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 18, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatalf("valid signed payload rejected: %v", err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=x'01' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.AuthorizeSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("corrupt signed payload authorized")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, raw, id); err != nil {
		t.Fatal(err)
	}
	// Iter2689: even a validly encoded *different* signed transaction is
	// not authority to broadcast the hash named in the journal row.
	_, otherRaw, _ := signedFixture93(t, 19)
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, otherRaw, id); err != nil {
		t.Fatal(err)
	}
	if err = s.AuthorizeSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("different signed transaction authorized by stale text hash")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, raw, id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET status='sent' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.AuthorizeSignedBroadcast(ctx, id, hash); err == nil {
		t.Fatal("terminal reservation authorized")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.AuthorizeSignedBroadcast(ctx, " "+id, hash); err == nil {
		t.Fatal("noncanonical claim ID authorized")
	}
	if err = s.AuthorizeSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatalf("restored attempt rejected: %v", err)
	}
}
