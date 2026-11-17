package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A receipt may preserve its transaction/block hash, gas and status while its
// logs or other receipt metadata change. The fenced resolver must not commit.
func TestFencedRecovery808RejectsChangedReceiptEvidence(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "receipt-evidence-808", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, observationID, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	observed.Chain.ReceiptEvidenceHash = common.HexToHash("0x1234")
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, id, 3, *fence, observed, observationID); err == nil || !strings.Contains(err.Error(), "canonical receipt changed") {
		t.Fatalf("changed receipt evidence accepted: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery broadcast a payout")
	}
}

func TestSendingRPCInspection808RejectsInvalidBoundary(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.InspectUnresolvedSendingOnChain(nil, nil, id, 3); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.InspectUnresolvedSendingOnChain(ctx, nil, id, 3); err != context.Canceled {
		t.Fatalf("cancellation not preserved: %v", err)
	}
	if _, err := (*Store)(nil).InspectUnresolvedSendingOnChain(context.Background(), nil, id, 3); err == nil {
		t.Fatal("nil store accepted")
	}
}
