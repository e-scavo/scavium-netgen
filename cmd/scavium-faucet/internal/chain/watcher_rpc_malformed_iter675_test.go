package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The client may return an apparently successful RPC call with malformed data.
// Such data is not proof of non-inclusion or a canonical transaction.
type malformedRPC675 struct {
	*fakeChainForWatcher
	receipt                   *types.Receipt
	firstHeader, secondHeader *types.Header
	headerCalls               int
	nilFirst, nilSecond       bool
}

func (c *malformedRPC675) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	if c.receipt != nil {
		return c.receipt, nil
	}
	return c.fakeChainForWatcher.TransactionReceipt(ctx, hash)
}
func (c *malformedRPC675) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.headerCalls++
	if c.headerCalls == 1 && c.firstHeader != nil {
		return c.firstHeader, nil
	}
	if c.headerCalls == 2 && c.secondHeader != nil {
		return c.secondHeader, nil
	}
	if (c.headerCalls == 1 && c.nilFirst) || (c.headerCalls == 2 && c.nilSecond) {
		return nil, nil
	}
	return c.fakeChainForWatcher.HeaderByNumber(ctx, n)
}
func TestWatcher675MalformedReceiptFailsClosed(t *testing.T) {
	hash := common.HexToHash("0x6751")
	for _, tc := range []struct {
		name    string
		receipt *types.Receipt
		message string
	}{
		{"missing-block", &types.Receipt{TxHash: hash, BlockHash: common.HexToHash("0x1"), Status: 1}, "invalid block"},
		{"negative-block", &types.Receipt{TxHash: hash, BlockHash: common.HexToHash("0x1"), BlockNumber: big.NewInt(-1), Status: 1}, "invalid block"},
		{"wrong-hash", &types.Receipt{TxHash: common.HexToHash("0x99"), BlockHash: common.HexToHash("0x1"), BlockNumber: big.NewInt(90), Status: 1}, "mismatched"},
		{"missing-block-hash", &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(90), Status: 1}, "empty block hash"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c675", TxHash: hash}}}
			rpc := &malformedRPC675{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100}, receipt: tc.receipt}
			err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("expected %s, got %v", tc.message, err)
			}
			if len(store.confirmed)+len(store.failed) != 0 {
				t.Fatal("malformed receipt finalized payout")
			}
		})
	}
}
func TestWatcher675MalformedCanonicalHeaderFailsClosed(t *testing.T) {
	hash := common.HexToHash("0x6752")
	for _, tc := range []struct {
		name          string
		first, second *types.Header
	}{
		{"first-nil", nil, &types.Header{Number: big.NewInt(90)}},
		{"first-negative", &types.Header{Number: big.NewInt(-1)}, nil},
		{"second-negative", nil, &types.Header{Number: big.NewInt(-1)}},
		{"second-nil", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c675", TxHash: hash}}}
			rpc := &malformedRPC675{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(90, 21000)}}, firstHeader: tc.first, secondHeader: tc.second}
			rpc.nilFirst = tc.name == "first-nil"
			rpc.nilSecond = tc.name == "second-nil"
			err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
			if err == nil || !strings.Contains(err.Error(), "malformed header") {
				t.Fatalf("expected malformed header error, got %v", err)
			}
			if len(store.confirmed)+len(store.failed) != 0 {
				t.Fatal("malformed header finalized payout")
			}
		})
	}
}
func TestWatcher675InvalidReceiptStatusFailsClosed(t *testing.T) {
	hash := common.HexToHash("0x6753")
	receipt := successReceipt(90, 21000)
	receipt.Status = 3
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c675", TxHash: hash}}}
	rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
	err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
	if err == nil || !strings.Contains(err.Error(), "invalid status") {
		t.Fatalf("expected invalid status error, got %v", err)
	}
	if len(store.confirmed)+len(store.failed) != 0 {
		t.Fatal("invalid status finalized payout")
	}
}
func TestWatcher675CancellationBeforeTerminalWrite(t *testing.T) {
	hash := common.HexToHash("0x6754")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c675", TxHash: hash}}}
	rpc := &cancelWatcherRPC672{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(90, 21000)}}, cancel: cancel, at: "head-2"}
	err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if len(store.confirmed)+len(store.failed) != 0 {
		t.Fatal("cancelled cycle finalized payout")
	}
}

// Embedding only ChainClient deliberately omits CanonicalHeaderClient.
type noHeaderRPC675 struct{ ChainClient }

func TestWatcher675MissingCanonicalRPCFailsClosed(t *testing.T) {
	hash := common.HexToHash("0x6755")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c675", TxHash: hash}}}
	rpc := &noHeaderRPC675{ChainClient: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(90, 21000)}}}
	err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
	if err == nil || !strings.Contains(err.Error(), "canonical header RPC unavailable") {
		t.Fatalf("expected missing canonical RPC error, got %v", err)
	}
	if len(store.confirmed)+len(store.failed) != 0 {
		t.Fatal("missing canonical RPC finalized payout")
	}
}
func TestWatcher675CanonicalReorgRemainsNonterminal(t *testing.T) {
	hash := common.HexToHash("0x6756")
	receipt := successReceipt(90, 21000)
	receipt.BlockHash = common.HexToHash("0xdead")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c675", TxHash: hash}}}
	rpc := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: receipt}}
	if err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatalf("canonical reorg should remain pending, got %v", err)
	}
	if len(store.confirmed)+len(store.failed) != 0 {
		t.Fatal("orphaned receipt finalized payout")
	}
}
