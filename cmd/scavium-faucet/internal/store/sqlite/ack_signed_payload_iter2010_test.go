package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2010: valid BLOB storage is not enough: a signed payload replaced by
// another valid transaction must not authorize an acknowledgement.
func TestAck2010RejectsReplacedSignedPayload(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-signed-payload-2010"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, original, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, original, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	_, replacement, _ := signedFixture93(t, 8)
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, replacement, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("replaced signed bytes accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("unexpected status %q", status)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, original, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired Ack: %v", err)
	}
}
