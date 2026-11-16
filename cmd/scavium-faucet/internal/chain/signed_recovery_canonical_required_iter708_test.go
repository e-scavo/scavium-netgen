package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A receipt-only client must not certify either success or failure as final.
func TestSigned708RequiresCanonicalClientForTerminalEvidence(t *testing.T) {
	raw, hash := inspectionSigned(t)
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		client := &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 102}, receipt: &types.Receipt{TxHash: hash, BlockHash: common.HexToHash("0x1234"), BlockNumber: big.NewInt(100), Status: status}}
		out, err := InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
		if err == nil || !strings.Contains(err.Error(), "canonical header") || out.Confirmed || out.Reverted {
			t.Fatalf("status %d accepted without canonical proof: %+v %v", status, out, err)
		}
		client.blockNumber = 100
		out, err = InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
		if err != nil || !out.ReceiptFound || out.Confirmed || out.Reverted || out.Confirmations != 1 {
			t.Fatalf("status %d pending inspection failed: %+v %v", status, out, err)
		}
	}
}
