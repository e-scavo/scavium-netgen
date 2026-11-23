package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2099: ownership revoked during the initial head read must be returned
// regardless of the RPC outcome. No receipt may be queried afterwards.
type revokedHead2099 struct {
	ChainClient
	revoke   func()
	response error
	receipts int
}

func (c *revokedHead2099) BlockNumber(context.Context) (uint64, error) {
	c.revoke()
	return 100, c.response
}
func (c *revokedHead2099) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	c.receipts++
	return nil, nil
}
func TestWatcher2099InitialHeadRevocation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response error
	}{{"successful-head", nil}, {"failed-head", errors.New("rpc disconnected")}} {
		t.Run(tc.name, func(t *testing.T) {
			sentinel := errors.New("lease revoked")
			revoked := false
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim", TxHash: common.HexToHash("0x01")}}}
			rpc := &revokedHead2099{ChainClient: &fakeChainForWatcher{}, revoke: func() { revoked = true }, response: tc.response}
			w := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1}, nil).WithSafetyGuard612(func(context.Context) error {
				if revoked {
					return sentinel
				}
				return nil
			})
			if err := w.watchReceipts(context.Background()); !errors.Is(err, sentinel) {
				t.Fatalf("expected revoked lease, got %v", err)
			}
			if rpc.receipts != 0 {
				t.Fatalf("queried %d receipts after ownership loss", rpc.receipts)
			}
		})
	}
}
