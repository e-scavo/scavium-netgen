package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A provider may return the same receipt pointer on multiple calls. Mutating
// it during a later head read must not change the earlier verified evidence.
type aliasRecovery744 struct {
	*recoveryRecheckClient699
	mutateAtHead int
}

func (c *aliasRecovery744) BlockNumber(ctx context.Context) (uint64, error) {
	c.headCalls++
	if c.headCalls == c.mutateAtHead {
		c.receipt.CumulativeGasUsed++
	}
	return c.inspectionClient.BlockNumber(ctx)
}

func TestRecovery744RejectsMutationDuringFirstHead(t *testing.T) {
	base, raw, h := recoveryClient699(t)
	c := &aliasRecovery744{recoveryRecheckClient699: base, mutateAtHead: 1}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, raw, 2)
	if err == nil || out.Confirmed || c.receiptCalls != 2 {
		t.Fatalf("first-head mutation not rejected: %+v err=%v receipts=%d", out, err, c.receiptCalls)
	}
}

func TestRecovery744StableAliasedReceipt(t *testing.T) {
	base, raw, h := recoveryClient699(t)
	base.receipt.CumulativeGasUsed = 21000
	c := &aliasRecovery744{recoveryRecheckClient699: base}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, raw, 2)
	if err != nil || !out.Confirmed || c.receiptCalls != 3 {
		t.Fatalf("stable alias rejected: %+v err=%v", out, err)
	}
}

// A mutated log payload must also be rejected, not merely scalar fields.
type aliasLogs744 struct{ *recoveryRecheckClient699 }

func (c *aliasLogs744) BlockNumber(ctx context.Context) (uint64, error) {
	c.headCalls++
	if c.headCalls == 1 {
		c.receipt.Logs[0].Data[0] ^= 0xff
	}
	return c.inspectionClient.BlockNumber(ctx)
}
func TestRecovery744RejectsAliasedLogMutationDuringHead(t *testing.T) {
	base, raw, h := recoveryClient699(t)
	base.receipt.Logs = []*types.Log{{Address: common.HexToAddress("0x1234"), TxHash: h, BlockHash: base.receipt.BlockHash, BlockNumber: 100, Data: []byte{1}}}
	c := &aliasLogs744{recoveryRecheckClient699: base}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, h, raw, 2)
	if err == nil || out.Confirmed {
		t.Fatalf("aliased log mutation accepted: %+v err=%v", out, err)
	}
}

func TestRecovery744SnapshotKeepsOriginalBlockNumber(t *testing.T) {
	base, raw, h := recoveryClient699(t)
	base.receipt.BlockNumber = big.NewInt(100)
	out, err := InspectSignedAttempt(context.Background(), base, 31337, h, raw, 2)
	if err != nil || out.BlockNumber != 100 {
		t.Fatalf("unexpected recovery: %+v err=%v", out, err)
	}
}
