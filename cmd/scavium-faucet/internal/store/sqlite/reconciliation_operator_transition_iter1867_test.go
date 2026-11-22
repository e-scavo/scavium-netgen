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

// Iter1867-1868: the public one-shot operator must release its lease after
// ambiguous receipts, and the next invocation must recover the same signed
// journal without broadcasting or creating a second confirmation.
func TestIter1867OneShotAmbiguityThenSuccessorRecovery(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	missing := &reconciliationRPC86{chainID: 31337, height: 110, receiptErr: ethereum.NotFound}
	first, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, missing, 3, "ambiguous-1867", 10*time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if first.Inspected != 1 || first.Unresolved != 1 || first.Resolved != 0 {
		t.Fatalf("first: %+v", first)
	}
	header := &types.Header{Number: big.NewInt(100)}
	canonical := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	second, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, canonical, 3, "successor-1868", 10*time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if second.Inspected != 1 || second.Unresolved != 0 || second.Resolved != 1 {
		t.Fatalf("second: %+v", second)
	}
	assertSingleConfirmation1076(t, s, claim)
	if missing.sends != 0 || canonical.sends != 0 {
		t.Fatal("operator retransmitted an existing signed payout")
	}
	third, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, canonical, 3, "repeat-1868", 10*time.Second, 1)
	if err != nil {
		t.Fatal(err)
	}
	if third.Inspected != 0 || third.Resolved != 0 || third.Unresolved != 0 {
		t.Fatalf("third: %+v", third)
	}
	assertSingleConfirmation1076(t, s, claim)
}
