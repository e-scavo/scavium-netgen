package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestWatcher411RejectsReceiptForDifferentTransaction(t *testing.T) {
	requested := common.HexToHash("0x1234")
	other := common.HexToHash("0x5678")
	for _, reverted := range []bool{false, true} {
		receipt := successReceipt(100, 21000)
		if reverted {
			receipt = revertedReceipt(100)
		}
		receipt.TxHash = other
		store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "identity411", TxHash: requested}}}
		chain := &fakeChainForWatcher{blockNum: 110, receipts: map[common.Hash]*types.Receipt{requested: receipt}}
		watcher := NewWatcher(store, chain, DefaultWatcherConfig(), nil)
		watcher.watchReceipts(context.Background())
		if len(store.confirmed) != 0 || len(store.failed) != 0 {
			t.Fatalf("foreign receipt caused terminal transition: reverted=%v", reverted)
		}
	}
}
