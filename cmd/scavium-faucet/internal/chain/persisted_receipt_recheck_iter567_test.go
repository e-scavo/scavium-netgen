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

type changingReceipt567 struct {
	*inspectionClient
	header    *types.Header
	reads     int
	second    *types.Receipt
	secondErr error
	cancel    context.CancelFunc
}

func (c *changingReceipt567) HeaderByNumber(context.Context, *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	return c.header, nil
}
func (c *changingReceipt567) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	c.reads++
	if c.reads == 2 {
		if c.cancel != nil {
			c.cancel()
		}
		return c.second, c.secondErr
	}
	return c.inspectionClient.TransactionReceipt(ctx, h)
}
func TestPersisted565RejectsChangedReceipt(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	original := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful}
	for _, tc := range []struct {
		name   string
		mutate func(*types.Receipt)
	}{
		{"block", func(r *types.Receipt) { r.BlockHash = common.HexToHash("0x22") }},
		{"status", func(r *types.Receipt) { r.Status = types.ReceiptStatusFailed }},
		{"transaction", func(r *types.Receipt) { r.TxHash = common.HexToHash("0x33") }},
		{"height", func(r *types.Receipt) { r.BlockNumber = big.NewInt(51) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			copyReceipt := *original
			tc.mutate(&copyReceipt)
			c := &changingReceipt567{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: original}, header: header, second: &copyReceipt}
			out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
			if err == nil || out.Confirmed {
				t.Fatalf("changed receipt accepted: %+v %v", out, err)
			}
		})
	}
}
func TestPersisted566RejectsMissingAndFailedRecheck(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	original := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful}
	for _, err2 := range []error{ethereum.NotFound, errors.New("rpc unavailable")} {
		c := &changingReceipt567{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: original}, header: header, secondErr: err2}
		out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
		if err == nil || out.Confirmed {
			t.Fatalf("failed recheck accepted: %+v %v", out, err)
		}
	}
}
func TestPersisted567StableAndCancelledRecheck(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	original := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful}
	c := &changingReceipt567{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: original}, header: header, second: original}
	out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
	if err != nil || !out.Confirmed || c.reads != 6 {
		t.Fatalf("stable receipt rejected: %+v %v reads=%d", out, err, c.reads)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.reads = 0
	c.cancel = cancel
	out, err = InspectPersistedPayout(ctx, c, ref, raw, 2)
	if !errors.Is(err, context.Canceled) || out.Confirmed {
		t.Fatalf("cancelled receipt accepted: %+v %v", out, err)
	}
}
