package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2011: a replacement signed transaction may use the SAME nonce and chain
// but a different private key. The immutable hash and sender must still bind.
func TestAck2011RejectsSameNonceDifferentSigner(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-signer-2011"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, original, sender := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, original, 7, sender, 31337); err != nil {
		t.Fatal(err)
	}
	_, replacement, _ := signedFixture93(t, 7)
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, replacement, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("different signer accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("status changed: %q", status)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, original, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repair: %v", err)
	}
}
