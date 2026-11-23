package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2092: ownership loss during a receipt RPC must not be hidden by an
// ordinary NotFound or a transport failure, even with a single pending claim.
type revokedReceiptRPC2092 struct {
	ChainClient
	revoke   func()
	response error
}

func (s *revokedReceiptRPC2092) BlockNumber(context.Context) (uint64, error) { return 100, nil }
func (s *revokedReceiptRPC2092) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	s.revoke()
	return nil, s.response
}
func TestWatcher2092RevokedReceiptOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response error
	}{
		{"not-found", ethereum.NotFound},
		{"transport", errors.New("rpc unavailable")},
		{"nil-receipt", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sentinel := errors.New("lease revoked")
			revoked := false
			hash := common.HexToHash("0x01")
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim", TxHash: hash}}}
			rpc := &revokedReceiptRPC2092{ChainClient: &fakeChainForWatcher{}, revoke: func() { revoked = true }, response: tc.response}
			w := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1}, nil).WithSafetyGuard612(func(context.Context) error {
				if revoked {
					return sentinel
				}
				return nil
			})
			if err := w.watchReceipts(context.Background()); !errors.Is(err, sentinel) {
				t.Fatalf("expected lease revocation, got %v", err)
			}
		})
	}
}
