package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A historical proof must not be accepted if its observation claims to have
// happened in the future or after the signed journal was resolved.
func TestRecovery1220ProofRejectsImpossibleObservationChronology(t *testing.T) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	token, err := s.AcquireReconciliationFence(ctx, "chronology-1220", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("chronology-1220")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
		t.Fatalf("baseline proof: %v", err)
	}
	var observationID int64
	if err := s.db.QueryRowContext(ctx, `SELECT observation_id FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&observationID); err != nil {
		t.Fatal(err)
	}
	future := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, future, claim); err == nil {
		t.Fatal("versioned signed journal accepted resolution rewrite after confirmation")
	}
	if proof, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil || proof == nil {
		t.Fatalf("rejected corruption damaged canonical confirmation proof: %+v %v", proof, err)
	}
}
