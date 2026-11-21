package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter1450: a historical transfer and a resolved journal cannot attribute
// the same EVM hash to different claims, even with different hex case.
func TestPrepare1450RejectsCrossLedgerOwnershipDrift(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	oldHash, oldRaw, sender := signedFixture93(t, 50)
	freshHash, freshRaw, freshSender := signedFixture93(t, 51)
	for _, id := range []string{"journal1450", "transfer1450", "fresh1450"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.PrepareSignedTransaction(ctx, "journal1450", oldHash, oldRaw, 50, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='journal1450'`, formatTime(time.Now().UTC())); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at) VALUES(?,?,?,?,'1','confirmed',1,21000,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "transfer1450", strings.ToUpper(oldHash.Hex()), sender.Hex(), sender.Hex()); err != nil {
		t.Fatal(err)
	}
	err := s.PrepareSignedTransaction(ctx, "fresh1450", freshHash, freshRaw, 51, freshSender, 31337)
	if err == nil || !strings.Contains(err.Error(), "historical transfer and signed journal disagree") {
		t.Fatalf("cross-ledger conflict accepted: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fresh1450'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial journal: %d %v", count, err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM transactions WHERE request_id='transfer1450'`); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "fresh1450", freshHash, freshRaw, 51, freshSender, 31337); err != nil {
		t.Fatalf("valid preparation rejected: %v", err)
	}
}

// Iter1451: the cross-ledger integrity gate must observe committed evidence
// written by another SQLite handle before authorizing its own INSERT.
func TestPrepare1451CrossConnectionLedgerOwnershipBarrier(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	oldHash, oldRaw, sender := signedFixture93(t, 52)
	newHash, newRaw, newSender := signedFixture93(t, 53)
	for _, id := range []string{"journal1451", "transfer1451", "fresh1451"} {
		if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err := first.PrepareSignedTransaction(ctx, "journal1451", oldHash, oldRaw, 52, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='journal1451'`, formatTime(time.Now().UTC())); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at) VALUES(?,?,?,?,'1','confirmed',1,21000,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "transfer1451", strings.ToUpper(oldHash.Hex()), sender.Hex(), sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := second.PrepareSignedTransaction(ctx, "fresh1451", newHash, newRaw, 53, newSender, 31337); err == nil || !strings.Contains(err.Error(), "historical transfer and signed journal disagree") {
		t.Fatalf("second connection accepted cross-ledger drift: %v", err)
	}
	var count int
	if err := first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fresh1451'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial durable preparation count=%d err=%v", count, err)
	}
}
