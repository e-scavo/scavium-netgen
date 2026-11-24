package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter2198: an error while resolving the signed journal must undo the
// transaction insert and sending->sent transition in the same SQLite tx.
func TestAck2198JournalResolutionFailureRollsBackAll(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-resolution-2198"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_resolution_2198 BEFORE UPDATE OF resolved_at ON signed_transaction_attempts BEGIN SELECT RAISE(ABORT,'injected journal resolution failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("journal resolution failure was accepted")
	}
	var status string
	var txRows, pending int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txRows); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || txRows != 0 || pending != 1 {
		t.Fatalf("partial commit after journal failure: status=%s tx=%d pending=%d", status, txRows, pending)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_resolution_2198`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
}

// Iter2199: SQLite RAISE(IGNORE) returns success but silently skips a journal
// UPDATE. Ack must verify the durable resolution actually affected one row.
func TestAck2199SilentJournalUpdateIgnoredFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-ignore-2199"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ignore_resolution_2199 BEFORE UPDATE OF resolved_at ON signed_transaction_attempts BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("silent journal update skip was acknowledged")
	}
	var status string
	var txRows, pending int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txRows); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || txRows != 0 || pending != 1 {
		t.Fatalf("silent skip left inconsistent state: %s %d %d", status, txRows, pending)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ignore_resolution_2199`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
}

// Iter2200: a BEFORE INSERT RAISE(IGNORE) can skip the transaction journal
// without returning an SQL error. Ack must not commit a sent claim without it.
func TestAck2200SilentTransactionInsertIgnoredFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-ignore-insert-2200"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ignore_insert_2200 BEFORE INSERT ON transactions BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("silent transaction insert skip was acknowledged")
	}
	var status string
	var txRows, pending int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txRows); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || txRows != 0 || pending != 1 {
		t.Fatalf("silent insert skip left inconsistent state: %s %d %d", status, txRows, pending)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ignore_insert_2200`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
}
