package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type inspectionClient struct {
	fakeClient
	receipt    *types.Receipt
	receiptErr error
}

func (c *inspectionClient) TransactionReceipt(_ context.Context, _ common.Hash) (*types.Receipt, error) {
	return c.receipt, c.receiptErr
}

func inspectionSigned(t *testing.T) ([]byte, common.Hash) {
	t.Helper()
	tx := types.NewTx(&types.LegacyTx{Nonce: 3, To: ptrAddress(common.HexToAddress("0x1234")), Value: big.NewInt(5), Gas: 21000, GasPrice: big.NewInt(1)})
	// Protected signature fields are sufficient for validating chain binding in
	// this read-only inspection; signature ownership is checked by EthSender.
	signed, err := tx.WithSignature(types.NewEIP155Signer(big.NewInt(31337)), make([]byte, 65))
	if err != nil {
		t.Fatal(err)
	}
	b, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	return b, signed.Hash()
}
func ptrAddress(a common.Address) *common.Address { return &a }
func TestInspectSignedAttemptUnminedIsNotSafeToRetry(t *testing.T) {
	b, h := inspectionSigned(t)
	c := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, b, 2)
	if err != nil || out.ReceiptFound || out.Confirmed || out.Reverted {
		t.Fatalf("unexpected evidence: %+v %v", out, err)
	}
}
func TestInspectSignedAttemptRequiresConfirmations(t *testing.T) {
	b, h := inspectionSigned(t)
	c := &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 100}, receipt: &types.Receipt{TxHash: h, BlockHash: common.HexToHash("0x11"), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, b, 2)
	if err != nil || !out.ReceiptFound || out.Confirmed {
		t.Fatalf("unexpected first block: %+v %v", out, err)
	}
	c.blockNumber = 101
	out, err = InspectSignedAttempt(context.Background(), c, 31337, h, b, 2)
	if err != nil || !out.Confirmed || out.Confirmations != 2 {
		t.Fatalf("unexpected confirmed: %+v %v", out, err)
	}
}
func TestInspectSignedAttemptRejectsCorruptionAndRPCErrors(t *testing.T) {
	b, h := inspectionSigned(t)
	c := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: errors.New("rpc offline")}
	if _, err := InspectSignedAttempt(context.Background(), c, 31337, common.HexToHash("0x22"), b, 1); err == nil {
		t.Fatal("hash mismatch accepted")
	}
	if _, err := InspectSignedAttempt(context.Background(), c, 31337, h, b, 1); err == nil {
		t.Fatal("rpc failure treated as missing receipt")
	}
	c.chainID = 1
	if _, err := InspectSignedAttempt(context.Background(), c, 31337, h, b, 1); err == nil {
		t.Fatal("wrong chain accepted")
	}
}
