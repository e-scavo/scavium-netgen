package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// AFTER triggers can undo successful writes without changing RowsAffected.
// Ack must verify the persisted postcondition in the same transaction.
func TestAck2201AfterInsertDeletesTransactionFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-after-delete-2201"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER delete_ack_2201 AFTER INSERT ON transactions BEGIN DELETE FROM transactions WHERE request_id=NEW.request_id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("accepted deleted transaction")
	}
	assertAck2201RolledBack(t, s, id)
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER delete_ack_2201`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
}
func TestAck2202AfterUpdateRestoresUnresolvedJournalFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-after-unresolve-2202"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER undo_resolution_2202 AFTER UPDATE OF resolved_at ON signed_transaction_attempts WHEN NEW.resolved_at IS NOT NULL BEGIN UPDATE signed_transaction_attempts SET resolved_at=NULL WHERE claim_id=NEW.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("accepted unresolved signed journal")
	}
	assertAck2201RolledBack(t, s, id)
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER undo_resolution_2202`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
}
func assertAck2201RolledBack(t *testing.T, s *Store, id string) {
	t.Helper()
	var status string
	var transactions, pending int
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || transactions != 0 || pending != 1 {
		t.Fatalf("partial ack: status=%s tx=%d pending=%d", status, transactions, pending)
	}
}

// Iter2203: a successful UPDATE may be undone by an AFTER trigger. Both
// signed journal and transaction insert must roll back with the claim.
func TestAck2203AfterRequestUpdateRestoresSendingFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "ack-after-request-2203"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER undo_ack_request_2203 AFTER UPDATE OF status ON requests WHEN NEW.status='sent' BEGIN UPDATE requests SET status='sending' WHERE id=NEW.id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("accepted restored sending status")
	}
	assertAck2201RolledBack(t, s, id)
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER undo_ack_request_2203`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
}
