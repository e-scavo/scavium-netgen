package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Cancellation must dominate preflight errors and must never trigger RPC.
func TestBatch969CancelledPreflightNeverContactsProvider(t *testing.T) {
	signed, hash := inspectionSigned(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := &batchMutatingClient959{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337}}}
	attempts := []DurableSignedAttempt{
		{ClaimID: "valid", Hash: hash, Signed: signed, ChainID: 31337},
		{ClaimID: "malformed", Hash: common.HexToHash("0x1234"), Signed: []byte{0xff}, ChainID: 31337},
	}
	for n := 0; n < 10; n++ {
		reports := InspectDurableAttempts(ctx, client, attempts, 2)
		if len(reports) != len(attempts) || client.calls != 0 {
			t.Fatalf("reports=%d calls=%d", len(reports), client.calls)
		}
		for _, r := range reports {
			if !errors.Is(r.Err, context.Canceled) || r.Inspection.Confirmed {
				t.Fatalf("unexpected report: %+v", r)
			}
		}
	}
}

func TestBatch970NilContextPreservesAllDiagnostics(t *testing.T) {
	attempts := []DurableSignedAttempt{{ClaimID: "a", Signed: make([]byte, 129*1024)}, {ClaimID: "b"}}
	reports := InspectDurableAttempts(nil, nil, attempts, 2)
	if len(reports) != 2 {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if r.Err == nil || r.ClaimID != attempts[i].ClaimID || r.Inspection.Confirmed {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
