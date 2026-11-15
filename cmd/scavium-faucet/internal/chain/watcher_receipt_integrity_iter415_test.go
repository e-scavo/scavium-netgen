package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A node or proxy can return a different receipt for the same hash between
// the first inspection and the final canonicality check. Do not finalize it.
type changingReceipt415 struct {
	*fakeChainForWatcher
	first, second *types.Receipt
	calls         int
}

func (c *changingReceipt415) TransactionReceipt(_ context.Context, _ common.Hash) (*types.Receipt, error) {
	c.calls++
	if c.calls == 1 {
		return c.first, nil
	}
	return c.second, nil
}
func TestWatcher415RejectsChangedReceiptMetadata(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*types.Receipt)
	}{
		{"transaction_index", func(r *types.Receipt) { r.TransactionIndex++ }},
		{"cumulative_gas", func(r *types.Receipt) { r.CumulativeGasUsed++ }},
		{"transaction_hash", func(r *types.Receipt) { r.TxHash = common.HexToHash("0x999") }},
		{"status", func(r *types.Receipt) { r.Status = types.ReceiptStatusFailed }},
		{"block_hash", func(r *types.Receipt) { r.BlockHash = common.HexToHash("0x999") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hash := common.HexToHash("0x415")
			first := successReceipt(100, 21000)
			first.TxHash = hash
			first.BlockHash = (&types.Header{Number: big.NewInt(100)}).Hash()
			second := *first
			tc.mutate(&second)
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "receipt415", TxHash: hash}}}
			chain := &changingReceipt415{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 110}, first: first, second: &second}
			NewWatcher(store, chain, WatcherConfig{BatchSize: 1, MinConfirmations: 2}, nil).watchReceipts(context.Background())
			if len(store.confirmed)+len(store.failed) != 0 {
				t.Fatal("changed receipt caused terminal transition")
			}
		})
	}
}
func TestWatcher415RejectsZeroBlockHash(t *testing.T) {
	hash := common.HexToHash("0x415")
	receipt := successReceipt(100, 21000)
	receipt.TxHash = hash
	// Force a zero block hash without the fake chain's automatic canonical fixture.
	chain := &changingReceipt415{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 110}, first: receipt, second: receipt}
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "receipt415", TxHash: hash}}}
	NewWatcher(store, chain, WatcherConfig{BatchSize: 1, MinConfirmations: 2}, nil).watchReceipts(context.Background())
	if chain.calls != 1 || len(store.confirmed)+len(store.failed) != 0 {
		t.Fatal("zero block hash must be rejected before reinspection")
	}
}
