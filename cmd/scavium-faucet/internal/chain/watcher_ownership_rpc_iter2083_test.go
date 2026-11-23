package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2083: losing the process lease during a blocking RPC must prevent
// subsequent RPC operations, even if the store inventory was valid.
type ownershipRPCSpy2083 struct {
	ChainClient
	onHead       func()
	onReceipt    func()
	receiptCalls int
}

func (s *ownershipRPCSpy2083) BlockNumber(ctx context.Context) (uint64, error) {
	if s.onHead != nil {
		s.onHead()
	}
	return 100, nil
}
func (s *ownershipRPCSpy2083) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	s.receiptCalls++
	if s.onReceipt != nil {
		s.onReceipt()
	}
	return &types.Receipt{TxHash: hash, BlockHash: common.HexToHash("0x02"), BlockNumber: types.NewBlockWithHeader(&types.Header{}).Number()}, nil
}
func TestWatcher2083RevocationAfterHeadStopsReceiptRPC(t *testing.T) {
	sentinel := errors.New("lease revoked")
	revoked := false
	hash := common.HexToHash("0x01")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim", TxHash: hash}}}
	rpc := &ownershipRPCSpy2083{ChainClient: &fakeChainForWatcher{}, onHead: func() { revoked = true }}
	w := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1}, nil).WithSafetyGuard612(func(context.Context) error {
		if revoked {
			return sentinel
		}
		return nil
	})
	if err := w.watchReceipts(context.Background()); !errors.Is(err, sentinel) {
		t.Fatalf("want lease error, got %v", err)
	}
	if rpc.receiptCalls != 0 {
		t.Fatalf("receipt RPC after lease loss: %d", rpc.receiptCalls)
	}
}
func TestWatcher2083RevocationAfterReceiptStopsHeaderRPC(t *testing.T) {
	sentinel := errors.New("lease revoked")
	revoked := false
	hash := common.HexToHash("0x01")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim", TxHash: hash}}}
	rpc := &ownershipRPCSpy2083{ChainClient: &fakeChainForWatcher{}, onReceipt: func() { revoked = true }}
	w := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1}, nil).WithSafetyGuard612(func(context.Context) error {
		if revoked {
			return sentinel
		}
		return nil
	})
	if err := w.watchReceipts(context.Background()); !errors.Is(err, sentinel) {
		t.Fatalf("want lease error, got %v", err)
	}
	if rpc.receiptCalls != 1 {
		t.Fatalf("expected one receipt RPC, got %d", rpc.receiptCalls)
	}
}
