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

// Iter2065: the second independent RPC observation must enforce the same
// nonnegative gas-price constraints as the initial receipt.
func TestWatcher2065RejectsNegativeGasPriceOnRecheck(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, field := range []string{"effective", "blob"} {
			t.Run(field+"/"+string(rune('0'+status)), func(t *testing.T) {
				hash := common.HexToHash("0x2065")
				first := successReceipt(90, 21000)
				first.Status = status
				base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
				normalized, err := base.TransactionReceipt(context.Background(), hash)
				if err != nil {
					t.Fatal(err)
				}
				second := *normalized
				if field == "effective" {
					second.EffectiveGasPrice = big.NewInt(-1)
				} else {
					second.BlobGasPrice = big.NewInt(-1)
				}
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2065", TxHash: hash}}}
				rpc := &recheckMalformed678{fakeChainForWatcher: base, second: &second}
				err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "negative gas price") {
					t.Fatalf("err=%v", err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("negative gas price finalized")
				}
			})
		}
	}
}
