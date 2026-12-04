package chain

import (
	"context"
	"io"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A real Watcher cycle, not just a method call, must safely process a pending
// receipt through the anchored read-only secondary when the selected node is
// offline. No broadcast or nonce action may occur through this fallback.
func TestWatcherReadCycle6396ReceiptViaAnchoredSecondary(t *testing.T) {
	primary, secondary := readNodes6388()
	txHash := common.HexToHash("0x6396")
	header := readHead6388(100, "confirmed")
	secondary.headers[100] = header
	secondary.receipt = &types.Receipt{TxHash: txHash, BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000, CumulativeGasUsed: 21000}
	calls := 0
	fallback, err := newWatcherReadFallback6388(context.Background(), primary, []string{"secondary"}, 31337, 12, func(context.Context, string) (ClosableChainClient, error) {
		calls++
		secondary.closed = false
		return secondary, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	primary.readErr = io.EOF
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-6396", TxHash: txHash}}}
	w := NewWatcher(store, fallback, WatcherConfig{PollInterval: time.Second, MinConfirmations: 1, BatchSize: 10}, nil)
	if err := w.watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.confirmed) != 1 || store.confirmed[0].claimID != "claim-6396" || calls < 4 || primary.sends != 0 || secondary.sends != 0 {
		t.Fatalf("confirmed=%+v calls=%d sends=%d/%d", store.confirmed, calls, primary.sends, secondary.sends)
	}
}
