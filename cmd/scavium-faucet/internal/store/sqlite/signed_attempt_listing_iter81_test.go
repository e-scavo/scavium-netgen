package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestListUnresolvedSignedAttemptsPreservesEvidence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "inspect-81"
	addr := common.HexToAddress("0x1234")
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, addr.Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, signer := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, signer, 31337); err != nil {
		t.Fatal(err)
	}
	attempts, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(attempts) != 1 {
		t.Fatalf("attempts %v err %v", attempts, err)
	}
	a := attempts[0]
	if a.ClaimID != id || a.Hash != hash || a.Nonce != 7 || a.Sender != signer || a.ChainID != 31337 || len(a.Signed) != len(signed) {
		t.Fatalf("unexpected attempt %+v", a)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("read-only list changed journal: %d %v", count, err)
	}
}
func TestListUnresolvedSignedAttemptsFailsClosedOnCorruption(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('bad-81','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES ('bad-81','invalid',x'01',1,'0x1234',31337,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListUnresolvedSignedAttempts(ctx); err == nil {
		t.Fatal("corrupt durable evidence accepted")
	}
}
