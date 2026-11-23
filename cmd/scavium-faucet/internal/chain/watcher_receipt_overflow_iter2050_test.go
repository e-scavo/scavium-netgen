package chain

import (
	"context"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2050-2052: a uint64 receipt can be valid at the RPC layer but cannot be
// represented by the signed INTEGER columns of the terminal SQLite writer.
// Both statuses and both confirmation-depth paths must fail before persistence.
func TestWatcher2050ReceiptSignedSQLiteBounds(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, tc := range []struct {
			name       string
			block, gas uint64
			want       string
		}{
			{"block-overflow", uint64(math.MaxInt64) + 1, 21000, "block number exceeds"},
			{"gas-overflow", 90, uint64(math.MaxInt64) + 1, "gas used exceeds"},
		} {
			for _, depth := range []uint64{0, 10} {
				t.Run(tc.name+"/status-"+string(rune('0'+status))+"/depth-"+string(rune('0'+depth/10)), func(t *testing.T) {
					hash := common.HexToHash("0x2050")
					receipt := &types.Receipt{Status: status, BlockNumber: new(big.Int).SetUint64(tc.block), GasUsed: tc.gas}
					store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2050", TxHash: hash}}}
					rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
					err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: depth}, nil).watchReceipts(context.Background())
					if err == nil || !strings.Contains(err.Error(), tc.want) {
						t.Fatalf("expected %s, got %v", tc.want, err)
					}
					if len(store.confirmed) != 0 || len(store.failed) != 0 {
						t.Fatal("overflow receipt finalized payout")
					}
				})
			}
		}
	}
}
