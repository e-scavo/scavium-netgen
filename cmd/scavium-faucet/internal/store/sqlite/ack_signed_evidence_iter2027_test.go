package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2027: a different SQLite connection can commit a signed journal change
// before Ack begins. Ack must inspect the committed journal, refuse contradictory
// evidence without changing the reservation, and succeed after repair.
func TestAck2027CrossConnectionSignedEvidenceFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-evidence-2027-cross-handle"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", sqliteDSN(path))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET sender_address=? WHERE claim_id=?`, common.HexToAddress("0x9999").Hex(), id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("cross-handle corruption accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("failed ack mutated reservation: %s", status)
	}
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET sender_address=? WHERE claim_id=?`, sender.Hex(), id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired ack: %v", err)
	}
}

// Iter2028: signed bytes can be overwritten by a committed second handle even
// when the journal hash and all textual metadata remain unchanged. The Ack
// snapshot must reauthenticate the bytes and preserve the claim on refusal.
func TestAck2028CrossConnectionSignedBytesFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-evidence-2028-cross-handle"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", sqliteDSN(path))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	altered := append([]byte(nil), raw...)
	altered[len(altered)-1] ^= 0x01
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, altered, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("committed signed bytes mutation accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("failed ack mutated reservation: %s", status)
	}
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, raw, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired ack: %v", err)
	}
}
