package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2053: a contradictory cumulative gas figure must never authorize a
// terminal state, including when the transaction has not yet reached depth.
func TestWatcher2053RejectsContradictoryCumulativeGas(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, depth := range []uint64{1, 20} {
			hash := common.HexToHash("0x2053")
			receipt := successReceipt(90, 21000)
			receipt.Status = status
			receipt.CumulativeGasUsed = 20999
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2053", TxHash: hash}}}
			rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
			err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: depth}, nil).watchReceipts(context.Background())
			if err == nil || !strings.Contains(err.Error(), "exceeds cumulative gas") {
				t.Fatalf("status=%d depth=%d: %v", status, depth, err)
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("contradictory receipt finalized payout")
			}
		}
	}
}
