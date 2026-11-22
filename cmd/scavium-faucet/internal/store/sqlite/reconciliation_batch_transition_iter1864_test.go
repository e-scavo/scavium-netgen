package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1864-1866: an operator may inspect an ambiguous signed payout repeatedly,
// but must not free its nonce or resolve its journal until canonical proof
// arrives. The later pass must consume the original signed transaction.
func TestIter1864BatchMissingReceiptThenCanonicalRecovery(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "batch-transition-1864", 20*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer s.ReleaseReconciliationFence(context.Background(), *token)
	missing := &reconciliationRPC86{chainID: 31337, height: 110, receiptErr: ethereum.NotFound}
	for i := 0; i < 2; i++ {
		result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, missing, 3, *token, 1)
		if err != nil {
			t.Fatalf("ambiguous pass %d: %v", i, err)
		}
		if result.Inspected != 1 || result.Resolved != 0 || result.Unresolved != 1 {
			t.Fatalf("ambiguous pass %d: %+v", i, result)
		}
	}
	var status string
	var total, unresolved, proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(*)-COUNT(resolved_at) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&total, &unresolved); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || total != 1 || unresolved != 1 || proofs != 0 || missing.sends != 0 {
		t.Fatalf("ambiguous mutation status=%s journal=%d unresolved=%d proofs=%d sends=%d", status, total, unresolved, proofs, missing.sends)
	}
	header := &types.Header{Number: big.NewInt(100)}
	canonical := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, canonical, 3, *token, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Inspected != 1 || result.Resolved != 1 || result.Unresolved != 0 {
		t.Fatalf("canonical pass: %+v", result)
	}
	assertSingleConfirmation1076(t, s, claim)
	if canonical.sends != 0 {
		t.Fatalf("canonical recovery retransmitted payout: %d", canonical.sends)
	}
	result, err = s.ReconcileConfirmedSignedTransactionsFenced(ctx, canonical, 3, *token, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Inspected != 0 || result.Resolved != 0 || result.Unresolved != 0 {
		t.Fatalf("replayed pass: %+v", result)
	}
	assertSingleConfirmation1076(t, s, claim)
}
