package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter2272: a journal UPDATE trigger can replace the resolution timestamp
// with another non-NULL value while RowsAffected and pending=0 both succeed.
func TestAck2272JournalResolutionTimestampTriggerRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack2272-resolution"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2272_corrupt AFTER UPDATE OF resolved_at ON signed_transaction_attempts BEGIN UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:00Z' WHERE claim_id=NEW.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("corrupted journal timestamp committed")
	}
	var status string
	var pending, rows int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 || rows != 0 {
		t.Fatalf("partial rollback: %s %d %d", status, pending, rows)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2272_corrupt`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("legitimate continuation: %v", err)
	}
}

// Iter2273: TEXT and BLOB with identical visible timestamp bytes must not
// authorize the same irreversible acknowledgement.
func TestAck2273JournalResolutionBlobTriggerRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack2273-resolution-blob"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2273_corrupt AFTER UPDATE OF resolved_at ON signed_transaction_attempts BEGIN UPDATE signed_transaction_attempts SET resolved_at=CAST(NEW.resolved_at AS BLOB) WHERE claim_id=NEW.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("BLOB journal resolution committed")
	}
	var status string
	var pending, rows int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 || rows != 0 {
		t.Fatalf("partial rollback: %s %d %d", status, pending, rows)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2273_corrupt`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("legitimate continuation: %v", err)
	}
}
