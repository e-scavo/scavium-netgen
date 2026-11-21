package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1314-1315: a caller cannot substitute a detached journal snapshot for
// the observation that was durably recorded under its reconciliation fence.
func TestRecordedResolverRejectsDetachedEvidence1314(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "resolver-identity-1314", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, observationID, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*SendingRPCInspection){
		func(v *SendingRPCInspection) { v.Evidence.ClaimID = "another-claim" },
		func(v *SendingRPCInspection) { v.Evidence.UnresolvedAttempt = nil },
		func(v *SendingRPCInspection) { v.Evidence.SignedAttemptCount = 2 },
		func(v *SendingRPCInspection) { v.Chain.Hash = common.HexToHash("0x999") },
	} {
		altered := *observed
		mutate(&altered)
		if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *fence, &altered, observationID); err == nil {
			t.Fatal("detached evidence accepted")
		}
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	// The valid, unchanged evidence must still be accepted.
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *fence, observed, observationID); err != nil {
		t.Fatal(err)
	}
}
