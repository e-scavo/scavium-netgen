package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type failingWatcherRPC669 struct {
	*fakeChainForWatcher
	receiptErr error
	headErr    error
}

func (c *failingWatcherRPC669) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	if c.receiptErr != nil {
		return nil, c.receiptErr
	}
	return c.fakeChainForWatcher.TransactionReceipt(ctx, h)
}
func (c *failingWatcherRPC669) BlockNumber(ctx context.Context) (uint64, error) {
	if c.headErr != nil {
		return 0, c.headErr
	}
	return c.fakeChainForWatcher.BlockNumber(ctx)
}
func TestWatcher669ReceiptRPCFailureIsNotNotFound(t *testing.T) {
	hash := common.HexToHash("0x669")
	for _, tc := range []struct {
		name       string
		err        error
		shouldFail bool
	}{
		{"not-found", ethereum.NotFound, false},
		{"transport-failure", errors.New("connection reset"), true},
		{"wrapped-not-found", errors.Join(errors.New("rpc"), ethereum.NotFound), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-669", TxHash: hash}}}
			client := &failingWatcherRPC669{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100}, receiptErr: tc.err}
			w := NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil)
			err := w.watchReceipts(context.Background())
			if (err != nil) != tc.shouldFail {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.shouldFail && !errors.Is(err, tc.err) {
				t.Fatalf("RPC error not preserved: %v", err)
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("RPC failure must not finalize payout")
			}
		})
	}
}
func TestWatcher669HeadRPCFailureStopsCycle(t *testing.T) {
	hash := common.HexToHash("0x6691")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-669", TxHash: hash}}}
	rpcErr := errors.New("head unavailable")
	client := &failingWatcherRPC669{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100}, headErr: rpcErr}
	w := NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil)
	err := w.watchReceipts(context.Background())
	if !errors.Is(err, rpcErr) || !strings.Contains(err.Error(), "block number") {
		t.Fatalf("unexpected head error: %v", err)
	}
	if len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("head RPC failure must not finalize payout")
	}
}

type recheckFailure669 struct {
	*fakeChainForWatcher
	failReceiptOn int
	failHeaderOn  int
	failHeadOn    int
	receiptCalls  int
	headerCalls   int
	headCalls     int
	rpcErr        error
}

func (c *recheckFailure669) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	c.receiptCalls++
	if c.receiptCalls == c.failReceiptOn {
		return nil, c.rpcErr
	}
	return c.fakeChainForWatcher.TransactionReceipt(ctx, h)
}
func (c *recheckFailure669) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.headerCalls++
	if c.headerCalls == c.failHeaderOn {
		return nil, c.rpcErr
	}
	return c.fakeChainForWatcher.HeaderByNumber(ctx, n)
}
func (c *recheckFailure669) BlockNumber(ctx context.Context) (uint64, error) {
	c.headCalls++
	if c.headCalls == c.failHeadOn {
		return 0, c.rpcErr
	}
	return c.fakeChainForWatcher.BlockNumber(ctx)
}
func TestWatcher669RecheckRPCFailureStopsBeforeTerminalWrite(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		receipt, header, head int
	}{
		{"first-header", 0, 1, 0}, {"second-receipt", 2, 0, 0},
		{"second-header", 0, 2, 0}, {"second-head", 0, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hash := common.HexToHash("0x6699")
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-669", TxHash: hash}}}
			rpcErr := errors.New("RPC disconnected")
			client := &recheckFailure669{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(90, 21000)}}, failReceiptOn: tc.receipt, failHeaderOn: tc.header, failHeadOn: tc.head, rpcErr: rpcErr}
			w := NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil)
			err := w.watchReceipts(context.Background())
			if !errors.Is(err, rpcErr) {
				t.Fatalf("RPC error not propagated: %v", err)
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("RPC outage finalized a claim")
			}
		})
	}
}
