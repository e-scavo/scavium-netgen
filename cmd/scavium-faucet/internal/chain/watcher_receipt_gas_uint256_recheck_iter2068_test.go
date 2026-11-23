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

// Iter2068: a valid initial receipt cannot authorize a terminal transition
// when the independent second RPC observation contains an oversized gas price.
func TestWatcher2068RejectsOversizedGasPriceOnRecheck(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, field := range []string{"effective", "blob"} {
			t.Run(field+"/"+string(rune('0'+status)), func(t *testing.T) {
				hash := common.HexToHash("0x2068")
				first := successReceipt(90, 21000)
				first.Status = status
				base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
				normalized, err := base.TransactionReceipt(context.Background(), hash)
				if err != nil {
					t.Fatal(err)
				}
				second := *normalized
				tooLarge := new(big.Int).Lsh(big.NewInt(1), 256)
				if field == "effective" {
					second.EffectiveGasPrice = tooLarge
				} else {
					second.BlobGasPrice = tooLarge
				}
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2068", TxHash: hash}}}
				rpc := &recheckMalformed678{fakeChainForWatcher: base, second: &second}
				err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "uint256 range") {
					t.Fatalf("err=%v", err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("oversized recheck gas price finalized")
				}
			})
		}
	}
}
