package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2060: independent recheck RPC evidence must obey the same ordering
// constraints as the first receipt; a valid first read never authorizes a
// malformed second read, even if its header remains canonical.
func TestWatcher2060RejectsRecheckLogIndexContradictions(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, tc := range []struct {
			name          string
			first, second uint
		}{{"duplicate", 7, 7}, {"descending", 8, 7}} {
			t.Run(tc.name, func(t *testing.T) {
				hash := common.HexToHash("0x2060")
				first := successReceipt(90, 21000)
				first.Status = status
				first.Logs = []*types.Log{{Index: 7}, {Index: 8}}
				base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
				normalized, err := base.TransactionReceipt(context.Background(), hash)
				if err != nil {
					t.Fatal(err)
				}
				second := *normalized
				second.Logs = []*types.Log{{Index: tc.first}, {Index: tc.second}}
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2060", TxHash: hash}}}
				rpc := &recheckMalformed678{fakeChainForWatcher: base, second: &second}
				err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "log indices are not strictly increasing") {
					t.Fatalf("status=%d err=%v", status, err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("malformed recheck finalized transaction")
				}
			})
		}
	}
}
