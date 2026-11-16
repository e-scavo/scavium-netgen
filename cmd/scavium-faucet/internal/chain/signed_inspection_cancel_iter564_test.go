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

type cancelReceipt564 struct {
	inspectionClient
	cancel context.CancelFunc
}

func (c *cancelReceipt564) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.cancel()
	return nil, ethereum.NotFound
}

type cancelHeight564 struct {
	inspectionClient
	cancel context.CancelFunc
}

func (c *cancelHeight564) BlockNumber(context.Context) (uint64, error) { c.cancel(); return 101, nil }

type nilInspection564 struct{ ChainClient }

func (*nilInspection564) ChainID(context.Context) (*big.Int, error) {
	panic("nil inspection client called")
}

func TestInspection562RejectsCancelledNotFound(t *testing.T) {
	b, h := inspectionSigned(t)
	ctx, cancel := context.WithCancel(context.Background())
	c := &cancelReceipt564{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337}}, cancel: cancel}
	out, err := InspectSignedAttempt(ctx, c, 31337, h, b, 1)
	if !errors.Is(err, context.Canceled) || out.ReceiptFound {
		t.Fatalf("cancelled receipt accepted: %+v %v", out, err)
	}
}
func TestInspection563RejectsCancelledHeight(t *testing.T) {
	b, h := inspectionSigned(t)
	ctx, cancel := context.WithCancel(context.Background())
	c := &cancelHeight564{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337}, receipt: &types.Receipt{TxHash: h, BlockHash: common.HexToHash("0x11"), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}}, cancel: cancel}
	out, err := InspectSignedAttempt(ctx, c, 31337, h, b, 1)
	if !errors.Is(err, context.Canceled) || out.ReceiptFound {
		t.Fatalf("cancelled height accepted: %+v %v", out, err)
	}
}
func TestInspection564RejectsNilAndCancelledInputs(t *testing.T) {
	b, h := inspectionSigned(t)
	var nilClient ChainClient = (*nilInspection564)(nil)
	for _, ctx := range []context.Context{nil, context.Background()} {
		if _, err := InspectSignedAttempt(ctx, nilClient, 31337, h, b, 1); err == nil {
			t.Fatal("invalid inspection dependencies accepted")
		}
	}
	if _, err := InspectPersistedPayout(context.Background(), nilClient, PersistedPayoutIdentity{}, b, 1); err == nil {
		t.Fatal("invalid persisted inspection client accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := InspectSignedAttempt(ctx, &inspectionClient{}, 31337, h, b, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
	if _, err := InspectPersistedPayout(ctx, &inspectionClient{}, PersistedPayoutIdentity{}, b, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation: %v", err)
	}
}
