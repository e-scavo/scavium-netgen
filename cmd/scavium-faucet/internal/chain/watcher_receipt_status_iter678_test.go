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

// A malformed status must fail even when a receipt has not reached the
// configured confirmation depth; it is not evidence of a pending payout.
func TestWatcher678RejectsInvalidStatusBeforeConfirmationDepth(t *testing.T) {
	hash := common.HexToHash("0x6781")
	receipt := successReceipt(100, 21000)
	receipt.Status = 7
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c678", TxHash: hash}}}
	rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
	err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 10}, nil).watchReceipts(context.Background())
	if err == nil || !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("expected invalid status before depth check, got %v", err)
	}
	if len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("invalid status finalized payout")
	}
}

type recheckMalformed678 struct {
	*fakeChainForWatcher
	calls  int
	second *types.Receipt
}

func (c *recheckMalformed678) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.calls++
	if c.calls == 2 {
		return c.second, nil
	}
	return c.fakeChainForWatcher.TransactionReceipt(ctx, hash)
}
func TestWatcher678RejectsMalformedSecondReceipt(t *testing.T) {
	hash := common.HexToHash("0x6782")
	for _, tc := range []struct {
		name   string
		modify func(*types.Receipt)
	}{
		{"negative-block", func(r *types.Receipt) { r.BlockNumber = big.NewInt(-1) }},
		{"wrong-transaction", func(r *types.Receipt) { r.TxHash = common.HexToHash("0x9999") }},
		{"empty-block-hash", func(r *types.Receipt) { r.BlockHash = common.Hash{} }},
		{"invalid-status", func(r *types.Receipt) { r.Status = 4 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c678", TxHash: hash}}}
			first := successReceipt(90, 21000)
			second := *first
			tc.modify(&second)
			rpc := &recheckMalformed678{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}, second: &second}
			err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
			if err == nil {
				t.Fatal("expected fail-stop for malformed recheck receipt")
			}
			if len(store.confirmed)+len(store.failed) != 0 {
				t.Fatal("malformed receipt finalized payout")
			}
		})
	}
}
func TestWatcher678LegitimateUnconfirmedReceiptRemainsPending(t *testing.T) {
	hash := common.HexToHash("0x6783")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c678", TxHash: hash}}}
	rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(100, 21000)}}
	if err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 10}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.confirmed)+len(store.failed) != 0 {
		t.Fatal("unconfirmed receipt finalized payout")
	}
}
