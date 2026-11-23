package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2014: lower-case journal compatibility must not weaken signed payload
// integrity: replacing the signed bytes with a different valid transaction
// still fails closed and leaves the claim reserved until evidence is repaired.
func TestAck2014LowercaseHashRejectsReplacedSignedBytes(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-lowercase-replacement-2014"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, original, sender := signedFixture93(t, 14)
	if err := s.PrepareSignedTransaction(ctx, id, hash, original, 14, sender, 31337); err != nil {
		t.Fatal(err)
	}
	_, replacement, _ := signedFixture93(t, 15)
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=?,signed_tx=? WHERE claim_id=?`, strings.ToLower(hash.Hex()), replacement, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("replacement accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("claim mutated: %q", status)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=? WHERE claim_id=?`, original, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired ack: %v", err)
	}
}
