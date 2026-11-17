package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// Even resolved history is not safe to discard when two claims have consumed
// the same sender/chain nonce. All recovery readers must fail closed.
func TestSignedNonce884RejectsDuplicateResolvedHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"old884a", "old884b", "new884"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
	}
	hash, signed, sender := signedFixture93(t, 71)
	for i, id := range []string{"old884a", "old884b"} {
		address := sender.Hex()
		if i == 1 {
			address = strings.ToLower(address)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, hash.Hex(), signed, 71, address); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.UnresolvedSignedTransactionCount(ctx); err == nil || !strings.Contains(err.Error(), "duplicate sender/chain nonce") {
		t.Fatalf("startup accepted duplicate history: %v", err)
	}
	if _, err := s.ListUnresolvedSignedAttempts(ctx); err == nil || !strings.Contains(err.Error(), "duplicate sender/chain nonce") {
		t.Fatalf("listing accepted duplicate history: %v", err)
	}
	if _, _, err := s.SignedTransactionAttempt(ctx, "old884a"); err == nil || !strings.Contains(err.Error(), "duplicate sender/chain nonce") {
		t.Fatalf("lookup accepted duplicate history: %v", err)
	}
	nextHash, nextSigned, nextSender := signedFixture93(t, 72)
	if err := s.PrepareSignedTransaction(ctx, "new884", nextHash, nextSigned, 72, nextSender, 31337); err == nil || !strings.Contains(err.Error(), "duplicate sender/chain nonce") {
		t.Fatalf("preparation accepted duplicate history: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new884'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("new journal row persisted: count=%d err=%v", count, err)
	}
}
