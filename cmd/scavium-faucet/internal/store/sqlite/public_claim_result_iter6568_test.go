package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter6568PublicKeyResultConfirmedERC20NoMutation(t *testing.T) {
	s, claim, evidence := ackAssetFixture6568(t, domain.TokenTypeERC20)
	ctx := context.Background()
	if err := s.Ack(ctx, claim.ID, evidence); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmObservedTransaction642(ctx, claim.ID, evidence.Hash, 9244591, 51527); err != nil {
		t.Fatal(err)
	}
	snapshot := func() map[string][16]string {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		state, err := snapshotAckTransactions2284(ctx, tx)
		if err != nil {
			t.Fatal(err)
		}
		return state
	}
	before := snapshot()
	for i := 0; i < 3; i++ {
		got, err := s.GetClaimByIdempotencyKeyWithPublicPayment6568(ctx, "ack-key-6568")
		if err != nil || got.ID != claim.ID || got.Status != domain.ClaimStatusConfirmed || got.TokenID != claim.TokenID ||
			got.Transaction == nil || got.Transaction.Hash != evidence.Hash {
			t.Fatalf("confirmed ERC20 result not recovered: %+v %v", got, err)
		}
		byID, err := s.GetClaimWithPublicPayment(ctx, got.ID)
		if err != nil || byID.Transaction == nil || byID.Transaction.Hash != got.Transaction.Hash {
			t.Fatalf("identifier aliases disagree: %+v %v", byID, err)
		}
	}
	after := snapshot()
	if !equalAckTransactions2284(before, after) {
		t.Fatal("GET changed transaction history")
	}
	var requests, journals, transactions int
	if err := s.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM requests),(SELECT count(*) FROM signed_transaction_attempts),(SELECT count(*) FROM transactions)`).Scan(&requests, &journals, &transactions); err != nil || requests != 1 || journals != 1 || transactions != 1 {
		t.Fatalf("GET created economic history: requests=%d journals=%d transactions=%d err=%v", requests, journals, transactions, err)
	}
}

func TestIter6568PublicKeyResultMissingAndCorruptFailClosed(t *testing.T) {
	s, claim, evidence := ackAssetFixture6568(t, domain.TokenTypeERC20)
	ctx := context.Background()
	if _, err := s.GetClaimByIdempotencyKeyWithPublicPayment6568(ctx, "absent-key-6568"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing key: %v", err)
	}
	if err := s.Ack(ctx, claim.ID, evidence); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE transactions SET tx_hash=CAST(tx_hash AS BLOB) WHERE request_id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetClaimByIdempotencyKeyWithPublicPayment6568(ctx, "ack-key-6568"); err == nil {
		t.Fatal("corrupt hash reported as recovered payment")
	}
}
