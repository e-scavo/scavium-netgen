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

// Iter5149: a receipt can disappear or mutate after the last canonical header
// lookup. Neither outcome may authorize resolution of a durable signed attempt.
type finalSignedReceiptDrift5149 struct {
	*recoveryRecheckClient699
	drift string
}

func (c *finalSignedReceiptDrift5149) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.receiptCalls++
	if c.receiptCalls == 3 {
		switch c.drift {
		case "missing":
			return nil, ethereum.NotFound
		case "metadata":
			receipt := snapshotReceipt685(c.inspectionClient.receipt)
			receipt.CumulativeGasUsed++
			return receipt, nil
		case "block":
			receipt := snapshotReceipt685(c.inspectionClient.receipt)
			receipt.BlockHash = common.HexToHash("0x1234")
			return receipt, nil
		}
	}
	return c.inspectionClient.TransactionReceipt(ctx, hash)
}

func TestSigned5149FinalReceiptEvidenceFence(t *testing.T) {
	for _, drift := range []string{"stable", "missing", "metadata", "block"} {
		t.Run(drift, func(t *testing.T) {
			base, raw, hash := recoveryClient699(t)
			base.receipt.BlockNumber = big.NewInt(100)
			c := &finalSignedReceiptDrift5149{recoveryRecheckClient699: base, drift: drift}
			result, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
			if drift == "stable" {
				if err != nil || !result.Confirmed || c.receiptCalls != 3 {
					t.Fatalf("stable: %+v %v calls=%d", result, err, c.receiptCalls)
				}
				return
			}
			if err == nil || result.Confirmed || !strings.Contains(err.Error(), "final signed recovery receipt") {
				t.Fatalf("late receipt drift accepted: %+v %v", result, err)
			}
		})
	}
}
