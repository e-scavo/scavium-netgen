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

// Iter2012: Ack must reject a committed payload replacement made by another
// SQLite connection, and recover only after that connection repairs the row.
func TestAck2012RejectsCrossConnectionSignedPayloadReplacement(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-cross-payload-2012"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, original, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, original, 7, sender, 31337); err != nil {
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
	_, replacement, _ := signedFixture93(t, 8)
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, replacement, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("committed replacement accepted: %v", err)
	}
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, original, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repair: %v", err)
	}
}
