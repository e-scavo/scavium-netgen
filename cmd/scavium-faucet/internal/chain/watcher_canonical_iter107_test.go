package chain

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWatcherRejectsNoncanonicalReceiptsIter107(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		hash := common.HexToHash("0x107")
		receipt := successReceipt(100, 21000)
		receipt.Status = status
		receipt.BlockHash = common.HexToHash("0xdeadbeef")
		store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "reorg107", TxHash: hash}}}
		client := &fakeChainForWatcher{blockNum: 105, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
		NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 2}, nil).watchReceipts(context.Background())
		if len(store.confirmed) != 0 || len(store.failed) != 0 {
			t.Fatalf("noncanonical receipt changed state: confirmed=%v failed=%v", store.confirmed, store.failed)
		}
	}
}
