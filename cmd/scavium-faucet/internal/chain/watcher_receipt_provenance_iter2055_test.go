package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWatcher2055RejectsConflictingLogProvenance(t *testing.T) {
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
				hash := common.HexToHash("0x2055")
				receipt := successReceipt(90, 21000)
				receipt.Status = status
				receipt.Logs = []*types.Log{{}}
				tc.mutate(receipt.Logs[0])
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2055", TxHash: hash}}}
				rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
				err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "contradicts receipt placement") {
					t.Fatalf("status=%d err=%v", status, err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("contradictory log finalized transaction")
				}
			})
		}
	}
}
