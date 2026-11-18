package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestBatch964MissingEnvelopeFailsBeforeRPC(t *testing.T) {
	_, hash := inspectionSigned(t)
	reports := InspectDurableAttempts(context.Background(), nil, []DurableSignedAttempt{{ClaimID: "missing-envelope", Hash: hash, ChainID: 31337}}, 2)
	if len(reports) != 1 || reports[0].Err == nil || !strings.Contains(reports[0].Err.Error(), "missing durable signed envelope") {
		t.Fatalf("reports: %+v", reports)
	}
}
func TestBatch965ZeroConfirmationThresholdFailsBeforeRPC(t *testing.T) {
	signed, hash := inspectionSigned(t)
	reports := InspectDurableAttempts(context.Background(), nil, []DurableSignedAttempt{{ClaimID: "zero-confirmations", Hash: hash, Signed: signed, ChainID: 31337}}, 0)
	if len(reports) != 1 || reports[0].Err == nil || !strings.Contains(reports[0].Err.Error(), "positive confirmation threshold") {
		t.Fatalf("reports: %+v", reports)
	}
}
func TestBatch966MalformedAndValidAttemptsKeepIndependentReports(t *testing.T) {
	signed, hash := inspectionSigned(t)
	attempts := []DurableSignedAttempt{{ClaimID: "invalid", Hash: common.Hash{}, Signed: signed, ChainID: 31337}, {ClaimID: "valid", Hash: hash, Signed: signed, ChainID: 31337}}
	reports := InspectDurableAttempts(context.Background(), nil, attempts, 2)
	if len(reports) != 2 || reports[0].Err == nil || reports[1].Err == nil || reports[0].ClaimID != "invalid" || reports[1].ClaimID != "valid" {
		t.Fatalf("reports: %+v", reports)
	}
}
