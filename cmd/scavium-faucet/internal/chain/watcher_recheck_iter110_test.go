package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The first receipt is canonical; a second inspection sees a reorg. The
// watcher must not persist a terminal transition for either receipt status.
type changingReceiptClient110 struct {
	*fakeChainForWatcher
	calls int
}

func (c *changingReceiptClient110) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.calls++
	if c.calls == 2 {
		return &types.Receipt{Status: types.ReceiptStatusSuccessful, BlockNumber: big.NewInt(100), BlockHash: common.HexToHash("0xbad"), GasUsed: 21000}, nil
	}
	return c.fakeChainForWatcher.TransactionReceipt(ctx, hash)
}
func TestWatcherRechecksReceiptBeforeTerminalTransitionIter110(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		hash := common.HexToHash("0x110")
		receipt := successReceipt(100, 21000)
		receipt.Status = status
		store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "reorg110", TxHash: hash}}}
		chain := &changingReceiptClient110{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 105, receipts: map[common.Hash]*types.Receipt{hash: receipt}}}
		NewWatcher(store, chain, WatcherConfig{BatchSize: 1, MinConfirmations: 2}, nil).watchReceipts(context.Background())
		if len(store.confirmed) != 0 || len(store.failed) != 0 {
			t.Fatalf("reorg changed terminal state: confirmed=%v failed=%v", store.confirmed, store.failed)
		}
		if chain.calls != 2 {
			t.Fatalf("receipt checks=%d, want 2", chain.calls)
		}
	}
}
