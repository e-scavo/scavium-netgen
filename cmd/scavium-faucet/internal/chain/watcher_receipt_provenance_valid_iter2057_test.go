package chain

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2057: populated, matching placement metadata remains valid. Both
// successful and reverted receipts retain their respective terminal paths.
func TestWatcher2057MatchingLogProvenancePreservesTerminalPaths(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		hash := common.HexToHash("0x2057")
		receipt := successReceipt(90, 21000)
		receipt.Status = status
		receipt.TransactionIndex = 2
		receipt.Logs = []*types.Log{{TxHash: hash, BlockHash: receipt.BlockHash, BlockNumber: 90, TxIndex: 2}}
		store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2057", TxHash: hash}}}
		rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
		if err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
			t.Fatalf("status=%d: %v", status, err)
		}
		if status == types.ReceiptStatusSuccessful && (len(store.confirmed) != 1 || len(store.failed) != 0) {
			t.Fatal("valid successful receipt did not confirm")
		}
		if status == types.ReceiptStatusFailed && (len(store.failed) != 1 || len(store.confirmed) != 0) {
			t.Fatal("valid reverted receipt did not fail")
		}
	}
}
