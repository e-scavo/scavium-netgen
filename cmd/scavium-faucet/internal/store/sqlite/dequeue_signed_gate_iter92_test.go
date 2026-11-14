package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestDequeueBlockedByUnresolvedSignedAttemptIter92(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	queued := testClaim("queued_gate_92")
	queued.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, queued); err != nil {
		t.Fatal(err)
	}
	sender := common.HexToAddress("0x1234")
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('sending_gate_92',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES ('sending_gate_92',?,?,7,?,31337,'2026-01-01T00:00:00Z')`, common.HexToHash("0x11").Hex(), []byte{1}, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	batch, err := s.DequeueBatch(ctx, 1)
	if !errors.Is(err, ErrUnresolvedSignedTransaction) || len(batch) != 0 {
		t.Fatalf("dequeue must fail closed: batch=%v err=%v", batch, err)
	}
	got, err := s.GetClaim(ctx, queued.ID)
	if err != nil || got.Status != domain.ClaimStatusQueued {
		t.Fatalf("claim changed while blocked: %#v %v", got, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='sending_gate_92'`); err != nil {
		t.Fatal(err)
	}
	// Resolving the journal does not make an in-flight sending claim safe.
	batch, err = s.DequeueBatch(ctx, 1)
	if err == nil || len(batch) != 0 {
		t.Fatalf("resolved journal must not bypass sending barrier: %#v %v", batch, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id='sending_gate_92'`); err != nil {
		t.Fatal(err)
	}
	batch, err = s.DequeueBatch(ctx, 1)
	if err != nil || len(batch) != 1 || batch[0].ID != queued.ID {
		t.Fatalf("dequeue after clearing sending reservation: %#v %v", batch, err)
	}
}

func TestDequeueFailsClosedIfSignedJournalUnavailableIter92(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `DROP TABLE signed_transaction_attempts`); err != nil {
		t.Fatal(err)
	}
	batch, err := s.DequeueBatch(ctx, 1)
	if err == nil || len(batch) != 0 {
		t.Fatalf("missing journal must fail closed: %#v %v", batch, err)
	}
}
