package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// An RPC provider may return the same block hash and execution status while
// changing other execution evidence between reads. Such a response cannot
// justify a terminal state transition.
func TestWatcher681ChangedExecutionMetadataRemainsPending(t *testing.T) {
	hash := common.HexToHash("0x6811")
	cases := []struct {
		name   string
		mutate func(*types.Receipt)
	}{
		{"type", func(r *types.Receipt) { r.Type = 2 }},
		{"contract-address", func(r *types.Receipt) { r.ContractAddress = common.HexToAddress("0x1234") }},
		{"effective-gas-price", func(r *types.Receipt) { r.EffectiveGasPrice = big.NewInt(42) }},
		{"blob-gas-used", func(r *types.Receipt) { r.BlobGasUsed = 1 }},
		{"blob-gas-price", func(r *types.Receipt) { r.BlobGasPrice = big.NewInt(1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			first := successReceipt(90, 21000)
			baseRPC := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
			normalized, err := baseRPC.TransactionReceipt(context.Background(), hash)
			if err != nil {
				t.Fatal(err)
			}
			second := *normalized
			tc.mutate(&second)
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c681", TxHash: hash}}}
			rpc := &recheckMalformed678{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}, second: &second}
			err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
			if err != nil {
				t.Fatalf("changed metadata must remain pending: %v", err)
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("changed metadata finalized payout")
			}
		})
	}
}

func TestWatcher681StableExecutionMetadataConfirms(t *testing.T) {
	hash := common.HexToHash("0x6812")
	first := successReceipt(90, 21000)
	first.Type = 2
	first.EffectiveGasPrice = big.NewInt(123)
	baseRPC := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
	normalized, err := baseRPC.TransactionReceipt(context.Background(), hash)
	if err != nil {
		t.Fatal(err)
	}
	second := *normalized
	second.EffectiveGasPrice = new(big.Int).Set(first.EffectiveGasPrice)
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c681", TxHash: hash}}}
	rpc := &recheckMalformed678{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}, second: &second}
	if err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.confirmed) != 1 || len(store.failed) != 0 {
		t.Fatalf("stable metadata should confirm: %+v", store)
	}
}

func TestWatcher681OptionalBigIntComparison(t *testing.T) {
	if !sameOptionalBigInt681(nil, nil) || sameOptionalBigInt681(nil, big.NewInt(0)) || sameOptionalBigInt681(big.NewInt(0), nil) || !sameOptionalBigInt681(big.NewInt(42), big.NewInt(42)) || sameOptionalBigInt681(big.NewInt(42), big.NewInt(43)) {
		t.Fatal("optional bigint comparison failed")
	}
}
