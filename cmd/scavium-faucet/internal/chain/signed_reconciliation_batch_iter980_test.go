package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// An oversized signed envelope is frozen as nil; it must not be reported as
// missing, which would conceal a corrupt or malicious journal payload.
func TestBatch980OversizedEnvelopePreservesDiagnostic(t *testing.T) {
	attempts := []DurableSignedAttempt{{ClaimID: "oversized", Hash: common.HexToHash("0x01"), ChainID: 31337, Signed: make([]byte, 128*1024+1)}}
	reports := InspectDurableAttempts(context.Background(), nil, attempts, 2)
	if len(reports) != 1 || reports[0].Err == nil || !strings.Contains(reports[0].Err.Error(), "too large") {
		t.Fatalf("wrong diagnostic: %+v", reports)
	}
}
