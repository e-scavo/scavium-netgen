package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

func TestInspectDurableAttemptsKeepsUnresolvedAndErrors(t *testing.T) {
	b, h := inspectionSigned(t)
	client := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}
	attempts := []DurableSignedAttempt{{ClaimID: "unmined", Hash: h, Signed: b, ChainID: 31337}, {ClaimID: "corrupt", Hash: common.HexToHash("0x9876"), Signed: b, ChainID: 31337}}
	reports := InspectDurableAttempts(context.Background(), client, attempts, 2)
	if len(reports) != 2 || reports[0].Err != nil || reports[0].Inspection.Confirmed || reports[1].Err == nil {
		t.Fatalf("unexpected reports %+v", reports)
	}
	client.receiptErr = errors.New("rpc down")
	reports = InspectDurableAttempts(context.Background(), client, attempts[:1], 2)
	if len(reports) != 1 || reports[0].Err == nil {
		t.Fatalf("rpc error lost %+v", reports)
	}
}
