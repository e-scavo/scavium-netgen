package chain

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type changingHead407 struct {
	*fakeChainForWatcher
	heights []uint64
	calls   int
}

func (c *changingHead407) BlockNumber(ctx context.Context) (uint64, error) {
	if c.calls < len(c.heights) {
		h := c.heights[c.calls]
		c.calls++
		return h, nil
	}
	return c.fakeChainForWatcher.BlockNumber(ctx)
}
func TestWatcher407RechecksCanonicalHeadBeforeTerminalTransition(t *testing.T) {
	for _, tc := range []struct {
		name           string
		status         uint64
		initial, final uint64
		want           bool
	}{
		{"success_head_reorg", types.ReceiptStatusSuccessful, 105, 100, false},
		{"revert_head_reorg", types.ReceiptStatusFailed, 105, 100, false},
		{"success_depth_stable", types.ReceiptStatusSuccessful, 105, 105, true},
		{"revert_depth_stable", types.ReceiptStatusFailed, 105, 105, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hash := common.HexToHash("0x407")
			receipt := successReceipt(100, 21000)
			receipt.Status = tc.status
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim407", TxHash: hash}}}
			chain := &changingHead407{fakeChainForWatcher: &fakeChainForWatcher{blockNum: tc.final, receipts: map[common.Hash]*types.Receipt{hash: receipt}}, heights: []uint64{tc.initial, tc.final}}
			NewWatcher(store, chain, WatcherConfig{BatchSize: 1, MinConfirmations: 3}, nil).watchReceipts(context.Background())
			got := len(store.confirmed) + len(store.failed)
			if (got == 1) != tc.want {
				t.Fatalf("terminal transitions=%d want transition=%v", got, tc.want)
			}
		})
	}
}
