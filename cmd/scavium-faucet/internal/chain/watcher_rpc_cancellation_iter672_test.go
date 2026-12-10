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

// The RPC may return an apparently successful or not-found response after the
// caller has cancelled. Neither observation may authorize a terminal write.
type cancelWatcherRPC672 struct {
	*fakeChainForWatcher
	cancel                   context.CancelFunc
	at                       string
	receipts, headers, heads int
	nilReceipt               bool
}

func (c *cancelWatcherRPC672) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.receipts++
	if c.at == "receipt-1" && c.receipts == 1 || c.at == "receipt-2" && c.receipts == 2 {
		c.cancel()
	}
	if c.nilReceipt || c.at == "nil-recheck" && c.receipts == 2 {
		return nil, nil
	}
	if c.at == "not-found" {
		c.cancel()
		return nil, ethereum.NotFound
	}
	return c.fakeChainForWatcher.TransactionReceipt(ctx, hash)
}
func (c *cancelWatcherRPC672) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	c.headers++
	if c.at == "header-1" && c.headers == 1 || c.at == "header-2" && c.headers == 2 {
		c.cancel()
	}
	return c.fakeChainForWatcher.HeaderByNumber(ctx, n)
}
func (c *cancelWatcherRPC672) BlockNumber(ctx context.Context) (uint64, error) {
	c.heads++
	if c.at == "head-1" && c.heads == 1 || c.at == "head-2" && c.heads == 2 {
		c.cancel()
	}
	return c.fakeChainForWatcher.BlockNumber(ctx)
}
func TestWatcher672LateRPCCancellationRejectsAllObservations(t *testing.T) {
	for _, at := range []string{"head-1", "receipt-1", "not-found", "header-1", "receipt-2", "header-2", "head-2"} {
		t.Run(at, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			hash := common.HexToHash("0x672")
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-672", TxHash: hash}}}
			rpc := &cancelWatcherRPC672{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(90, 21000)}}, cancel: cancel, at: at}
			watcher := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil)
			err := watcher.watchReceipts(ctx)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation, got %v", err)
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("cancelled RPC finalized payment")
			}
		})
	}
}
func TestWatcher672NilReceiptWithoutNotFoundFailsClosed(t *testing.T) {
	hash := common.HexToHash("0x6721")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-672", TxHash: hash}}}
	rpc := &cancelWatcherRPC672{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100}, nilReceipt: true}
	watcher := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil)
	err := watcher.watchReceipts(context.Background())
	if err == nil || !strings.Contains(err.Error(), "nil without error") {
		t.Fatalf("expected ambiguous receipt failure, got %v", err)
	}
	if len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("nil RPC receipt finalized payment")
	}
}

func TestWatcher672NilRecheckReceiptFailsClosed(t *testing.T) {
	hash := common.HexToHash("0x6722")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim-672", TxHash: hash}}}
	rpc := &cancelWatcherRPC672{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(90, 21000)}}, at: "nil-recheck"}
	watcher := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil)
	err := watcher.watchReceipts(context.Background())
	if err == nil || !strings.Contains(err.Error(), "nil without error") {
		t.Fatalf("expected ambiguous recheck failure, got %v", err)
	}
	if len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("ambiguous recheck finalized payment")
	}
}
