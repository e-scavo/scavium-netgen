package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 3382: a historical observation whose timestamp was rewritten into an
// equivalent but noncanonical representation must never authorize an ACK.
func TestRecovery3382RejectsReencodedObservationTimestamp(t *testing.T) {
	ctx := context.Background()
	s, id := setupSendingRPC235(t)
	defer s.Close()
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "owner-3382", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, observationID, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	var original string
	if err := s.db.QueryRowContext(ctx, `SELECT observed_at FROM reconciliation_observations WHERE id=?`, observationID).Scan(&original); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET observed_at=replace(observed_at,'Z','+00:00') WHERE id=?`, observationID); err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, observationID, *fence, observed.Chain); err == nil {
		t.Fatal("reencoded observation authorized ACK")
	}
	assertPendingWithoutProof320(t, s, id)
	// 3383: restoration of the exact committed timestamp permits the same
	// legitimate canonical receipt to resolve without rebroadcasting.
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_observations SET observed_at=? WHERE id=?`, original, observationID); err != nil {
		t.Fatal(err)
	}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, observationID, *fence, observed.Chain); err != nil {
		t.Fatalf("restored canonical evidence: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("confirmation unexpectedly rebroadcast")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
}
