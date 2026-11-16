package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter748: a missing receipt is unresolved, not proof that the transaction
// never propagated. A changed network must fail closed before reporting it.
type missingReceiptNetwork750 struct {
	*inspectionClient
	checks        int
	switchNetwork bool
}

func (c *missingReceiptNetwork750) ChainID(context.Context) (*big.Int, error) {
	c.checks++
	if c.switchNetwork && c.checks > 1 {
		return big.NewInt(1), nil
	}
	return big.NewInt(31337), nil
}

func TestRecovery750MissingReceiptRejectsNetworkSwitch(t *testing.T) {
	raw, hash := inspectionSigned(t)
	client := &missingReceiptNetwork750{inspectionClient: &inspectionClient{receiptErr: ethereum.NotFound}, switchNetwork: true}
	out, err := InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err == nil || !strings.Contains(err.Error(), "chain ID mismatch") || out.ReceiptFound || out.Confirmed || client.checks != 2 {
		t.Fatalf("missing receipt on wrong network accepted: %+v err=%v checks=%d", out, err, client.checks)
	}
}

func TestRecovery750MissingReceiptStableNetworkUnresolved(t *testing.T) {
	raw, hash := inspectionSigned(t)
	client := &missingReceiptNetwork750{inspectionClient: &inspectionClient{receiptErr: ethereum.NotFound}}
	out, err := InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err != nil || out.ReceiptFound || out.Confirmed || out.Reverted || client.checks != 2 {
		t.Fatalf("stable missing receipt not unresolved: %+v err=%v checks=%d", out, err, client.checks)
	}
}

func TestRecovery750RejectsReceiptTypeDifferentFromSignedEnvelope(t *testing.T) {
	raw, hash := inspectionSigned(t) // EIP-155 protected legacy envelope, type 0.
	client := &inspectionClient{
		fakeClient: fakeClient{chainID: 31337, blockNumber: 100},
		receipt:    &types.Receipt{TxHash: hash, BlockHash: common.HexToHash("0x11"), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, Type: types.DynamicFeeTxType},
	}
	out, err := InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err == nil || !strings.Contains(err.Error(), "transaction type mismatch") || out.ReceiptFound || out.Confirmed {
		t.Fatalf("wrong receipt type accepted: %+v err=%v", out, err)
	}
	client.receipt.Type = types.LegacyTxType
	out, err = InspectSignedAttempt(context.Background(), client, 31337, hash, raw, 2)
	if err != nil || !out.ReceiptFound || out.Confirmed || out.Confirmations != 1 {
		t.Fatalf("matching pending receipt type rejected: %+v err=%v", out, err)
	}
}
