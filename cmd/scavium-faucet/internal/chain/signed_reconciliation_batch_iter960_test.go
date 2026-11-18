package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestBatch960DuplicateClaimIdentityFailsClosed(t *testing.T) {
	signed, hash := inspectionSigned(t)
	a := DurableSignedAttempt{ClaimID: "same", Hash: hash, Signed: signed, ChainID: 31337}
	reports := InspectDurableAttempts(context.Background(), nil, []DurableSignedAttempt{a, a}, 1)
	if len(reports) != 2 {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if r.Err == nil || !strings.Contains(r.Err.Error(), "duplicate") {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
func TestBatch961RejectsInvalidIdentityBeforeRPC(t *testing.T) {
	signed, hash := inspectionSigned(t)
	reports := InspectDurableAttempts(context.Background(), nil, []DurableSignedAttempt{
		{ClaimID: "zero-hash", Hash: common.Hash{}, Signed: signed, ChainID: 31337},
		{ClaimID: "zero-chain", Hash: hash, Signed: signed, ChainID: 0},
	}, 1)
	if len(reports) != 2 {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if r.Err == nil || !strings.Contains(r.Err.Error(), "identity") {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
