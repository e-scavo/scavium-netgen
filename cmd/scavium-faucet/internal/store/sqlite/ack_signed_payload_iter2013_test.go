package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2013: Ethereum transaction hashes are case-insensitive hex identifiers.
// The journal's historical hash validation accepted lower-case hashes, but
// payload revalidation introduced in Iter2009 compared them case-sensitively.
// Preserve both checks while accepting a fully valid lower-case journal.
func TestAck2013AcceptsLowercaseSignedJournalHash(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack-lowercase-journal-2013"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 13)
	if err := s.PrepareSignedTransaction(ctx, id, hash, raw, 13, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=? WHERE claim_id=?`, strings.ToLower(hash.Hex()), id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("lowercase valid journal rejected: %v", err)
	}
}
