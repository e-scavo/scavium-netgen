package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A hostile or buggy RPC adapter can return the same mutable receipt object on
// both calls. The first observation must not change under the watcher's feet.
type aliasedReceiptClient687 struct {
	*fakeChainForWatcher
	receipt *types.Receipt
	calls   int
	mutate  func(*types.Receipt)
}

func (c *aliasedReceiptClient687) TransactionReceipt(_ context.Context, _ common.Hash) (*types.Receipt, error) {
	c.calls++
	if c.calls == 2 && c.mutate != nil {
		c.mutate(c.receipt)
	}
	return c.receipt, nil
}
func receiptAliasFixture687(hash common.Hash) *types.Receipt {
	r := successReceipt(90, 21000)
	r.TxHash = hash
	r.BlockHash = (&types.Header{Number: big.NewInt(90)}).Hash()
	r.EffectiveGasPrice = big.NewInt(17)
	r.Logs = []*types.Log{{Address: common.HexToAddress("0x1234"), Topics: []common.Hash{common.HexToHash("0x9876")}, Data: []byte{1, 2, 3}}}
	return r
}
func TestWatcher687MutableAliasedRPCReceiptCannotFinalize(t *testing.T) {
	hash := common.HexToHash("0x6871")
	cases := []struct {
		name   string
		mutate func(*types.Receipt)
	}{
		{"gas-used", func(r *types.Receipt) { r.GasUsed++ }},
		{"block-number-bigint", func(r *types.Receipt) { r.BlockNumber.SetUint64(91) }},
		{"effective-gas-price-bigint", func(r *types.Receipt) { r.EffectiveGasPrice.SetUint64(18) }},
		{"nested-log-data", func(r *types.Receipt) { r.Logs[0].Data[0]++ }},
		{"nested-log-topic", func(r *types.Receipt) { r.Logs[0].Topics[0] = common.HexToHash("0x9999") }},
		{"nested-log-address", func(r *types.Receipt) { r.Logs[0].Address = common.HexToAddress("0x2222") }},
		{"receipt-status", func(r *types.Receipt) { r.Status = types.ReceiptStatusFailed }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c687", TxHash: hash}}}
			client := &aliasedReceiptClient687{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100}, receipt: receiptAliasFixture687(hash), mutate: tc.mutate}
			err := NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
			if err != nil {
				t.Fatalf("changed RPC observation should remain pending: %v", err)
			}
			if client.calls != 2 {
				t.Fatalf("expected two receipt reads, got %d", client.calls)
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("aliased RPC mutation finalized payout")
			}
		})
	}
}
func TestWatcher687StableAliasedRPCReceiptCanConfirm(t *testing.T) {
	hash := common.HexToHash("0x6872")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c687", TxHash: hash}}}
	client := &aliasedReceiptClient687{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100}, receipt: receiptAliasFixture687(hash)}
	if err := NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.confirmed) != 1 || len(store.failed) != 0 {
		t.Fatal("stable RPC evidence did not confirm")
	}
}
func TestWatcher687ReceiptSnapshotDeepCopy(t *testing.T) {
	src := receiptAliasFixture687(common.HexToHash("0x6873"))
	src.BlobGasPrice = big.NewInt(33)
	src.PostState = []byte{5, 6}
	copy := snapshotReceipt685(src)
	src.BlockNumber.SetUint64(999)
	src.EffectiveGasPrice.SetUint64(999)
	src.BlobGasPrice.SetUint64(999)
	src.PostState[0] = 9
	src.Logs[0].Data[0] = 9
	src.Logs[0].Topics[0] = common.Hash{}
	if copy.BlockNumber.Uint64() != 90 || copy.EffectiveGasPrice.Uint64() != 17 || copy.BlobGasPrice.Uint64() != 33 || copy.PostState[0] != 5 || copy.Logs[0].Data[0] != 1 || copy.Logs[0].Topics[0] == (common.Hash{}) {
		t.Fatal("RPC receipt snapshot shares mutable nested evidence")
	}
}
