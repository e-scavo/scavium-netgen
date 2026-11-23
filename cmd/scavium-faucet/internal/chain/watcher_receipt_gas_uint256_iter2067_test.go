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

// Iter2067: arbitrary-precision RPC gas prices cannot exceed the EVM uint256
// range, even when the receipt has not yet reached confirmation depth.
func TestWatcher2067RejectsOversizedGasPrice(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, field := range []string{"effective", "blob"} {
			t.Run(field+"/"+string(rune('0'+status)), func(t *testing.T) {
				hash := common.HexToHash("0x2067")
				r := successReceipt(90, 21000)
				r.Status = status
				tooLarge := new(big.Int).Lsh(big.NewInt(1), 256)
				if field == "effective" {
					r.EffectiveGasPrice = tooLarge
				} else {
					r.BlobGasPrice = tooLarge
				}
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2067", TxHash: hash}}}
				rpc := &fakeChainForWatcher{blockNum: 90, receipts: map[common.Hash]*types.Receipt{hash: r}}
				err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 10}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "uint256 range") {
					t.Fatalf("err=%v", err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("oversized gas price finalized")
				}
			})
		}
	}
}
