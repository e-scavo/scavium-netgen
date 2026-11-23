package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2054: the second receipt RPC response is untrusted independently of
// the first. Contradictory cumulative gas must stop finality before storage.
func TestWatcher2054RejectsRecheckCumulativeGasContradiction(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		hash := common.HexToHash("0x2054")
		first := successReceipt(90, 21000)
		first.Status = status
		base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
		normalized, err := base.TransactionReceipt(context.Background(), hash)
		if err != nil {
			t.Fatal(err)
		}
		second := *normalized
		second.CumulativeGasUsed = 20999
		store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2054", TxHash: hash}}}
		rpc := &recheckMalformed678{fakeChainForWatcher: base, second: &second}
		err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
		if err == nil || !strings.Contains(err.Error(), "exceeds cumulative gas") {
			t.Fatalf("status=%d: %v", status, err)
		}
		if len(store.confirmed) != 0 || len(store.failed) != 0 {
			t.Fatal("contradictory recheck finalized payout")
		}
	}
}
