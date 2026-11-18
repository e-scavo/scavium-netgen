package chain

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestBatch967PreflightRejectsMalformedLaterEnvelopeWithoutRPC(t *testing.T) {
	signed, hash := inspectionSigned(t)
	client := &batchMutatingClient959{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}}
	attempts := []DurableSignedAttempt{
		{ClaimID: "valid", Hash: hash, Signed: signed, ChainID: 31337},
		{ClaimID: "bad", Hash: hash, Signed: []byte{0xff}, ChainID: 31337},
		{ClaimID: "wrong-chain", Hash: hash, Signed: signed, ChainID: 1},
		{ClaimID: "wrong-hash", Hash: common.HexToHash("0x1234"), Signed: signed, ChainID: 31337},
	}
	reports := InspectDurableAttempts(context.Background(), client, attempts, 2)
	if len(reports) != 4 || client.calls != 1 {
		t.Fatalf("reports=%d rpc=%d", len(reports), client.calls)
	}
	if reports[0].Err != nil {
		t.Fatalf("valid attempt: %v", reports[0].Err)
	}
	for i := 1; i < len(reports); i++ {
		if reports[i].Err == nil || reports[i].Inspection.Confirmed {
			t.Fatalf("invalid attempt %d: %+v", i, reports[i])
		}
	}
	if !strings.Contains(reports[1].Err.Error(), "decode") {
		t.Fatalf("decode diagnostic lost: %v", reports[1].Err)
	}
}

func TestBatch968PreflightRejectsMalformedEnvelopesWithoutProvider(t *testing.T) {
	signed, hash := inspectionSigned(t)
	attempts := []DurableSignedAttempt{
		{ClaimID: "bad-encoding", Hash: hash, Signed: []byte{0xff}, ChainID: 31337},
		{ClaimID: "bad-network", Hash: hash, Signed: signed, ChainID: 1},
		{ClaimID: "bad-hash", Hash: common.HexToHash("0x1234"), Signed: signed, ChainID: 31337},
	}
	reports := InspectDurableAttempts(context.Background(), nil, attempts, 2)
	if len(reports) != len(attempts) {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if r.Err == nil || r.Inspection.Confirmed {
			t.Fatalf("attempt %d: %+v", i, r)
		}
	}
}
