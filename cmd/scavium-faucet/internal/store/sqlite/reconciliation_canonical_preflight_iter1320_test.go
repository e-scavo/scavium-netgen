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

func TestRecordedResolverRejectsUnboundReceiptMetadata1320_1321(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "canonical-1320", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, id, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, claim, 3, *fence)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func(*SendingRPCInspection)
		want   string
	}{
		{"missing fingerprint", func(r *SendingRPCInspection) { r.Chain.ReceiptEvidenceHash = common.Hash{} }, "fingerprint"},
		{"missing block hash", func(r *SendingRPCInspection) { r.Chain.BlockHash = common.Hash{} }, "metadata"},
		{"missing block number", func(r *SendingRPCInspection) { r.Chain.BlockNumber = 0 }, "metadata"},
		{"invalid gas", func(r *SendingRPCInspection) { r.Chain.GasUsed = 0 }, "metadata"},
		{"reverted status disguised as success", func(r *SendingRPCInspection) { r.Chain.ReceiptStatus = 0 }, "metadata"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clone := *observed
			tc.mutate(&clone)
			err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *fence, &clone, id)
			if err == nil || (!strings.Contains(err.Error(), tc.want) && !strings.Contains(err.Error(), "detached from signed journal evidence")) {
				t.Fatalf("invalid historical receipt accepted: %v", err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("unexpected claim state %q: %v", status, err)
			}
		})
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
	if err := s.resolveRecordedConfirmedInspection322(ctx, rpc, claim, 3, *fence, observed, id); err != nil {
		t.Fatalf("legitimate canonical recovery: %v", err)
	}
}
