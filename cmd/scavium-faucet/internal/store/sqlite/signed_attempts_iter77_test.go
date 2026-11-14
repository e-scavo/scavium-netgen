package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestSignedAttemptDurableFailClosedAndAck(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"attempt-a", "attempt-b"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex())
		if err != nil {
			t.Fatal(err)
		}
	}
	hash, signedA, addr := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, "attempt-a", hash, signedA, 7, addr, 31337); err != nil {
		t.Fatal(err)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("count %d err %v", count, err)
	}
	hashB, signedB, addrB := signedFixture93(t, 8)
	if err := s.PrepareSignedTransaction(ctx, "attempt-b", hashB, signedB, 8, addrB, 31337); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("second payout must be blocked: %v", err)
	}
	storedHash, signed, err := s.SignedTransactionAttempt(ctx, "attempt-a")
	if err != nil || storedHash != hash || len(signed) != len(signedA) {
		t.Fatalf("journal read hash %s signed %x err %v", storedHash, signed, err)
	}
	// A journaled acknowledgement must include the exact signed hash.
	if err := s.Ack(ctx, "attempt-a", domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	count, err = s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("after ack count %d err %v", count, err)
	}
	if err := s.PrepareSignedTransaction(ctx, "attempt-b", hashB, signedB, 8, addrB, 31337); err != nil {
		t.Fatalf("new attempt after ack: %v", err)
	}
}
