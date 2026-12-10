package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type canonicalInspectionClient87 struct {
	inspectionClient
	header    *types.Header
	headerErr error
}

func (c *canonicalInspectionClient87) HeaderByNumber(_ context.Context, _ *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	return c.header, c.headerErr
}
func TestSignedAttemptRejectsOrphanReceipt87(t *testing.T) {
	b, h := inspectionSigned(t)
	header := &types.Header{Number: big.NewInt(100)}
	c := &canonicalInspectionClient87{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 102}, receipt: &types.Receipt{TxHash: h, BlockHash: common.HexToHash("0x1234"), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}}, header: header}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, b, 2)
	if err == nil || out.Confirmed {
		t.Fatalf("orphaned receipt accepted: %+v %v", out, err)
	}
	c.receipt.BlockHash = header.Hash()
	out, err = InspectSignedAttempt(context.Background(), c, 31337, h, b, 2)
	if err != nil || !out.Confirmed {
		t.Fatalf("canonical receipt rejected: %+v %v", out, err)
	}
	c.headerErr = errors.New("header rpc unavailable")
	if _, err = InspectSignedAttempt(context.Background(), c, 31337, h, b, 2); err == nil {
		t.Fatal("header RPC failure accepted")
	}
	c.headerErr = nil
	c.header = nil
	if _, err = InspectSignedAttempt(context.Background(), c, 31337, h, b, 2); err == nil {
		t.Fatal("missing canonical header accepted")
	}
}
