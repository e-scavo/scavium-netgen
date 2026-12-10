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

type recoveryRecheckClient699 struct {
	inspectionClient
	header           *types.Header
	receiptCalls     int
	headerCalls      int
	headCalls        int
	secondReceipt    *types.Receipt
	secondReceiptErr error
	mutateSecond     func(*types.Receipt)
	secondHeader     *types.Header
	secondHeaderErr  error
	secondHead       uint64
	secondHeadErr    error
}

func (c *recoveryRecheckClient699) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	c.receiptCalls++
	if c.receiptCalls == 2 {
		if c.mutateSecond != nil {
			c.mutateSecond(c.receipt)
		}
		if c.secondReceiptErr != nil {
			return nil, c.secondReceiptErr
		}
		if c.secondReceipt != nil {
			return c.secondReceipt, nil
		}
	}
	return c.inspectionClient.TransactionReceipt(ctx, h)
}
func (c *recoveryRecheckClient699) HeaderByNumber(_ context.Context, _ *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.headerCalls++
	if c.headerCalls == 2 {
		if c.secondHeaderErr != nil {
			return nil, c.secondHeaderErr
		}
		if c.secondHeader != nil {
			return c.secondHeader, nil
		}
	}
	return c.header, nil
}
func (c *recoveryRecheckClient699) BlockNumber(_ context.Context) (uint64, error) {
	c.headCalls++
	if c.headCalls == 2 {
		if c.secondHeadErr != nil {
			return 0, c.secondHeadErr
		}
		return c.secondHead, nil
	}
	return c.inspectionClient.BlockNumber(context.Background())
}
func recoveryClient699(t *testing.T) (*recoveryRecheckClient699, []byte, common.Hash) {
	t.Helper()
	raw, h := inspectionSigned(t)
	header := &types.Header{Number: big.NewInt(100)}
	receipt := &types.Receipt{TxHash: h, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	return &recoveryRecheckClient699{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 102}, receipt: receipt}, header: header, secondHead: 102}, raw, h
}
func TestRecovery699StableCanonicalDoubleRead(t *testing.T) {
	c, raw, h := recoveryClient699(t)
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, raw, 2)
	if err != nil || !out.Confirmed || out.Confirmations != 3 || c.receiptCalls != 3 || c.headerCalls != 4 || c.headCalls != 2 {
		t.Fatalf("evidence=%+v err=%v calls=%d/%d/%d", out, err, c.receiptCalls, c.headerCalls, c.headCalls)
	}
}
func TestRecovery699RejectsChangedEvidence(t *testing.T) {
	cases := []struct {
		name   string
		change func(*recoveryRecheckClient699)
	}{
		{"receipt-moved", func(c *recoveryRecheckClient699) {
			x := *c.receipt
			x.BlockHash = common.HexToHash("0xbeef")
			c.secondReceipt = &x
		}},
		{"receipt-gas", func(c *recoveryRecheckClient699) { x := *c.receipt; x.GasUsed++; c.secondReceipt = &x }},
		{"receipt-not-found", func(c *recoveryRecheckClient699) { c.secondReceiptErr = ethereum.NotFound }},
		{"header-moved", func(c *recoveryRecheckClient699) {
			c.secondHeader = &types.Header{Number: big.NewInt(100), Extra: []byte("reorg")}
		}},
		{"header-rpc-error", func(c *recoveryRecheckClient699) { c.secondHeaderErr = errors.New("rpc down") }},
		{"height-regressed", func(c *recoveryRecheckClient699) { c.secondHead = 100 }},
		{"height-rpc-error", func(c *recoveryRecheckClient699) { c.secondHeadErr = errors.New("rpc down") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, raw, h := recoveryClient699(t)
			tc.change(c)
			out, err := InspectSignedAttempt(context.Background(), c, 31337, h, raw, 2)
			if err == nil || out.Confirmed || out.Reverted {
				t.Fatalf("accepted changed evidence %+v %v", out, err)
			}
		})
	}
}
func TestRecovery699RejectsAliasedMutation(t *testing.T) {
	c, raw, h := recoveryClient699(t)
	c.secondReceipt = c.receipt
	c.mutateSecond = func(r *types.Receipt) { r.GasUsed++ }
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, raw, 2)
	if err == nil || out.Confirmed || out.Reverted {
		t.Fatalf("mutable aliased RPC evidence accepted: %+v %v", out, err)
	}
}
