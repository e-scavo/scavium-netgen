package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2056: a safe first receipt does not authorize finality when the
// independent second RPC observation contains conflicting event provenance.
func TestWatcher2056RejectsRecheckLogProvenance(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, tc := range []struct {
			name   string
			mutate func(*types.Log)
		}{
			{"tx-hash", func(l *types.Log) { l.TxHash = common.HexToHash("0xbad") }},
			{"block-hash", func(l *types.Log) { l.BlockHash = common.HexToHash("0xbad") }},
			{"block-number", func(l *types.Log) { l.BlockNumber = 89 }},
			{"tx-index", func(l *types.Log) { l.TxIndex = 3 }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				hash := common.HexToHash("0x2056")
				first := successReceipt(90, 21000)
				first.Status = status
				first.Logs = []*types.Log{{}}
				base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
				normalized, err := base.TransactionReceipt(context.Background(), hash)
				if err != nil {
					t.Fatal(err)
				}
				second := *normalized
				second.Logs = []*types.Log{{}}
				tc.mutate(second.Logs[0])
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2056", TxHash: hash}}}
				rpc := &recheckMalformed678{fakeChainForWatcher: base, second: &second}
				err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "contradicts receipt placement") {
					t.Fatalf("status=%d err=%v", status, err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("contradictory recheck finalized transaction")
				}
			})
		}
	}
}
