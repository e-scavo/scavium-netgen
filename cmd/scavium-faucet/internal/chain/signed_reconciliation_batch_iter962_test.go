package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"testing"
)

type cancelOnReceipt962 struct {
	inspectionClient
	cancel context.CancelFunc
}

func (c *cancelOnReceipt962) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.cancel()
	return nil, ethereum.NotFound
}
func TestBatch962CancellationDuringLastRPCInvalidatesReport(t *testing.T) {
	signed, hash := inspectionSigned(t)
	ctx, cancel := context.WithCancel(context.Background())
	client := &cancelOnReceipt962{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337}}, cancel: cancel}
	reports := InspectDurableAttempts(ctx, client, []DurableSignedAttempt{{ClaimID: "last", Hash: hash, Signed: signed, ChainID: 31337}}, 2)
	if len(reports) != 1 || !errors.Is(reports[0].Err, context.Canceled) || reports[0].Inspection.Confirmed {
		t.Fatalf("unexpected reports: %+v", reports)
	}
}

func TestBatch963CancellationDuringFirstRPCMarksAllSuccessorsUnresolved(t *testing.T) {
	signed, hash := inspectionSigned(t)
	ctx, cancel := context.WithCancel(context.Background())
	client := &cancelOnReceipt962{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337}}, cancel: cancel}
	attempts := []DurableSignedAttempt{
		{ClaimID: "first", Hash: hash, Signed: signed, ChainID: 31337},
		{ClaimID: "second", Hash: hash, Signed: signed, ChainID: 31337},
	}
	reports := InspectDurableAttempts(ctx, client, attempts, 2)
	if len(reports) != len(attempts) {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if !errors.Is(r.Err, context.Canceled) || r.Inspection.Confirmed {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
