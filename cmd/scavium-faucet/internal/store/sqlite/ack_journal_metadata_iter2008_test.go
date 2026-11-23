package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	_ "modernc.org/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2008: a different SQLite connection can commit corrupted signed
// metadata before Ack. The acknowledgement must validate the durable row,
// not rely on the PrepareSignedTransaction caller's in-memory evidence.
func TestAck2008RejectsCommittedCrossConnectionSignedMetadata(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-cross-2008"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	// A second connection to the same on-disk DB, as opposed to a new :memory: DB.
	var path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET chain_id=? WHERE claim_id=?`, []byte("31337"), id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("cross-connection corruption accepted: %v", err)
	}
	var status string
	if err := other.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("unexpected status %q", status)
	}
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET chain_id=31337 WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired: %v", err)
	}
}
