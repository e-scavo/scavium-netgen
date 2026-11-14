package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestSignedAttemptCannotBeAcknowledgedOrRequeuedWithoutReconciliation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "journal-guard"
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	hash, signed, addr := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, addr, 31337); err != nil {
		t.Fatal(err)
	}
	for _, candidate := range []common.Hash{{}, common.HexToHash("0x5678")} {
		if err := s.Ack(ctx, id, domain.Transaction{Hash: candidate}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
			t.Fatalf("ack %s: %v", candidate, err)
		}
	}
	if err := s.Fail(ctx, id, "rpc error", 3); err == nil {
		t.Fatal("journaled claim was requeued")
	}
	if err := s.ReleaseUnsentClaim(ctx, id); err == nil {
		t.Fatal("journaled claim was released")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = ?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%s err=%v", status, err)
	}
	n, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || n != 1 {
		t.Fatalf("journal count=%d err=%v", n, err)
	}
}
