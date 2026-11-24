package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2137: a provider can mix omitted (zero) and populated log indices.
// Once an index has been populated, a later zero is impossible as a
// canonical position and must not authorize either terminal transition.
func TestWatcher2137RejectsZeroLogIndexAfterPopulatedIndex(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		hash := common.HexToHash("0x2137")
		receipt := successReceipt(90, 21000)
		receipt.Status = status
		receipt.Logs = []*types.Log{{Index: 3}, {Index: 0}}
		store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2137", TxHash: hash}}}
		rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
		err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
		if err == nil || !strings.Contains(err.Error(), "log indices are not strictly increasing") {
			t.Fatalf("status=%d err=%v", status, err)
		}
		if len(store.confirmed) != 0 || len(store.failed) != 0 {
			t.Fatal("ambiguous receipt finalized")
		}
	}
}
