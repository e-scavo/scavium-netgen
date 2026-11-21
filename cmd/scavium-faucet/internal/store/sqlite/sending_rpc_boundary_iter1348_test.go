package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func TestCanonicalInspectionBoundary1348To1350(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	report, err := s.InspectUnresolvedSendingOnChain(context.Background(), &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2)
	if err != nil {
		t.Fatal(err)
	}
	expected := report.Chain.Hash.Hex()
	if err := validateInspectionBoundary1348(report, expected); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		change func(*SendingRPCInspection)
	}{
		{"1348 contradictory receipt", func(r *SendingRPCInspection) { r.Chain.Confirmed = true }},
		{"1349 unrelated hash", func(r *SendingRPCInspection) { r.Chain.Hash = common.HexToHash("0xdead") }},
		{"1350 unrelated claim", func(r *SendingRPCInspection) { r.ClaimID = "different-claim" }},
		{"1350 unrelated journal hash", func(r *SendingRPCInspection) {
			v := *r.Evidence.UnresolvedAttempt
			v.TxHash = common.HexToHash("0xbeef").Hex()
			r.Evidence.UnresolvedAttempt = &v
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bad := *report
			tc.change(&bad)
			if err := validateInspectionBoundary1348(&bad, expected); err == nil {
				t.Fatal("accepted inconsistent canonical inspection")
			}
		})
	}
}
