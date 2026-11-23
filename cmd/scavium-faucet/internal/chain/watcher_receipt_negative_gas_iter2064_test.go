package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2064: an impossible signed gas price must never authorize a terminal
// transition, even if the RPC returns a canonical and sufficiently deep block.
func TestWatcher2064RejectsNegativeGasPrices(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, field := range []string{"effective", "blob"} {
			t.Run(field+"/"+string(rune('0'+status)), func(t *testing.T) {
				hash := common.HexToHash("0x2064")
				receipt := successReceipt(90, 21000)
				receipt.Status = status
				if field == "effective" {
					receipt.EffectiveGasPrice = big.NewInt(-1)
				} else {
					receipt.BlobGasPrice = big.NewInt(-1)
				}
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2064", TxHash: hash}}}
				rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
				err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "negative gas price") {
					t.Fatalf("err=%v", err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("invalid receipt finalized")
				}
			})
		}
	}
}
