package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter2746: losing the caller's response after a committed ACK cannot undo the
// durable transition. Reopening the database must not authorize a replay ACK.
func TestAck2746CommittedResponseLostAfterReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "lost-ack.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 76)
	id := "lost-ack-2746"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 76, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	// The response is deliberately discarded: simulate a process that never
	// communicates the successful commit to its caller.
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var status string
	var resolved, txCount int
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || resolved != 1 || txCount != 1 {
		t.Fatalf("reopened state status=%s resolved=%d tx=%d", status, resolved, txCount)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("duplicate ACK after lost response accepted")
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil || txCount != 1 {
		t.Fatalf("duplicate transaction count=%d error=%v", txCount, err)
	}
}

// Iter2747: an interrupted ACK before commit must leave the signed journal
// unresolved, so recovery can distinguish it from a lost response after commit.
func TestAck2747RejectedCommitSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "before-commit.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 77)
	id := "before-commit-2747"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 77, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_ack_2747 BEFORE UPDATE OF status ON requests WHEN NEW.status='sent' BEGIN SELECT RAISE(ABORT,'interrupted commit 2747'); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("unexpected ACK success")
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var status string
	var pending, txCount int
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 || txCount != 0 {
		t.Fatalf("partial commit status=%s pending=%d tx=%d", status, pending, txCount)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_ack_2747`); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("recovered ACK: %v", err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("duplicate recovered ACK accepted")
	}
}
