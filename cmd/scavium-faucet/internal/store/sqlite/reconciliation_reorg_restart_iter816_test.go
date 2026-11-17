package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A previously observed successful receipt must not authorize a payout after
// its block becomes noncanonical. Recovery may succeed only after a new,
// canonical observation is persisted and independently rechecked.
func TestFencedRecovery816ReorgAfterObservationThenRecover(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "reorg-816", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	original := &types.Header{Number: big.NewInt(100)}
	replacement := &types.Header{Number: big.NewInt(100), Extra: []byte("replacement-816")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: original, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: original.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, oid, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	if !observed.Chain.Confirmed {
		t.Fatal("expected initially canonical final receipt")
	}
	// The old receipt is now orphaned, even though its transaction and block
	// numbers and confirmation depth have not changed.
	rpc.header = replacement
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *fence, observed, oid); err == nil {
		t.Fatal("orphaned historical observation authorized confirmation")
	}
	assertPendingWithoutProof320(t, s, claim)
	if rpc.sends != 0 {
		t.Fatal("reorg recovery broadcast payout")
	}
	// An entirely new canonical receipt can be accepted, but only after a new
	// durable observation and another independent canonicality check.
	rpc.receipt = &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: replacement.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err != nil {
		t.Fatalf("new canonical observation rejected: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proof count=%d err=%v", proofs, err)
	}
	if err := s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *fence); err == nil {
		t.Fatal("duplicate confirmation accepted")
	}
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcast payout")
	}
}
