package chain

import (
	"context"
	"math"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWatcherRevertedReceiptRequiresConfirmationsIter105(t *testing.T) {
	h := common.HexToHash("0x105")
	for _, tc := range []struct {
		name        string
		height      uint64
		wantFailure bool
	}{
		{"before_depth", 102, false}, {"at_depth", 103, true}, {"chain_behind", 99, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim105", TxHash: h}}}
			client := &fakeChainForWatcher{blockNum: tc.height, receipts: map[common.Hash]*types.Receipt{h: revertedReceipt(100)}}
			w := NewWatcher(store, client, WatcherConfig{BatchSize: 10, MinConfirmations: 3}, nil)
			w.watchReceipts(context.Background())
			if (len(store.failed) == 1) != tc.wantFailure || len(store.confirmed) != 0 {
				t.Fatalf("failed=%v confirmed=%v", store.failed, store.confirmed)
			}
		})
	}
}

func TestWatcherRejectsInvalidReceiptBlocksIter106(t *testing.T) {
	h := common.HexToHash("0x106")
	cases := []struct {
		name    string
		receipt *types.Receipt
	}{
		{"nil_block", &types.Receipt{Status: types.ReceiptStatusSuccessful}},
		{"negative", &types.Receipt{Status: types.ReceiptStatusFailed, BlockNumber: big.NewInt(-1)}},
		{"oversized", &types.Receipt{Status: types.ReceiptStatusFailed, BlockNumber: new(big.Int).Lsh(big.NewInt(1), 65)}},
		{"future", revertedReceipt(math.MaxUint64)},
		{"unknown_status", &types.Receipt{Status: 7, BlockNumber: big.NewInt(1)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim106", TxHash: h}}}
			client := &fakeChainForWatcher{blockNum: 10, receipts: map[common.Hash]*types.Receipt{h: tc.receipt}}
			NewWatcher(store, client, WatcherConfig{BatchSize: 10, MinConfirmations: 1}, nil).watchReceipts(context.Background())
			if len(store.failed) != 0 || len(store.confirmed) != 0 {
				t.Fatalf("invalid receipt changed claim: failed=%v confirmed=%v", store.failed, store.confirmed)
			}
		})
	}
}
