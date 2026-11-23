package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2059: populated log indices cannot repeat or move backwards within a
// single transaction receipt. Preserve legacy RPC fixtures with omitted zero
// indices and reject contradictory evidence before any terminal persistence.
func TestWatcher2059RejectsDuplicateOrDescendingLogIndices(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, tc := range []struct {
			name    string
			indices []uint
		}{
			{"duplicate", []uint{7, 7}}, {"descending", []uint{8, 7}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				hash := common.HexToHash("0x2059")
				receipt := successReceipt(90, 21000)
				receipt.Status = status
				receipt.Logs = []*types.Log{{Index: tc.indices[0]}, {Index: tc.indices[1]}}
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2059", TxHash: hash}}}
				rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
				err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
				if err == nil || !strings.Contains(err.Error(), "log indices are not strictly increasing") {
					t.Fatalf("status=%d err=%v", status, err)
				}
				if len(store.confirmed) != 0 || len(store.failed) != 0 {
					t.Fatal("contradictory logs finalized transaction")
				}
			})
		}
	}
}

func TestWatcher2059AcceptsIncreasingOrOmittedLogIndices(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, tc := range []struct {
			name    string
			indices []uint
		}{
			{"increasing", []uint{7, 8}}, {"legacy-omitted", []uint{0, 0}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				hash := common.HexToHash("0x2059")
				receipt := successReceipt(90, 21000)
				receipt.Status = status
				receipt.Logs = []*types.Log{{Index: tc.indices[0]}, {Index: tc.indices[1]}}
				store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2059", TxHash: hash}}}
				rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
				if err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
					t.Fatalf("status=%d err=%v", status, err)
				}
				if status == types.ReceiptStatusSuccessful && len(store.confirmed) != 1 {
					t.Fatal("valid receipt not confirmed")
				}
				if status == types.ReceiptStatusFailed && len(store.failed) != 1 {
					t.Fatal("valid reverted receipt not failed")
				}
			})
		}
	}
}
