package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
)

func TestInspectRejectsZeroThresholdAndUnknownReceiptStatus86(t *testing.T) {
	b, h := inspectionSigned(t)
	c := &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 101}, receipt: &types.Receipt{TxHash: h, BlockHash: common.HexToHash("0x12"), BlockNumber: big.NewInt(100), Status: 3}}
	if _, err := InspectSignedAttempt(context.Background(), c, 31337, h, b, 0); err == nil {
		t.Fatal("zero threshold accepted")
	}
	if _, err := InspectSignedAttempt(context.Background(), c, 31337, h, b, 2); err == nil {
		t.Fatal("unknown receipt status accepted")
	}
}
