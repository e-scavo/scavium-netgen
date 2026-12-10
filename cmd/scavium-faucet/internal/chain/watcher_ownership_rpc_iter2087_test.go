package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2085-2087: revocation during any canonical inspection RPC must
// prevent the next RPC, not merely the final persistent state transition.
type stagedOwnershipRPC2087 struct {
	*fakeChainForWatcher
	onCall                   func(string, int)
	receipts, headers, heads int
}

func (s *stagedOwnershipRPC2087) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	s.receipts++
	r, e := s.fakeChainForWatcher.TransactionReceipt(ctx, hash)
	if s.onCall != nil {
		s.onCall("receipt", s.receipts)
	}
	return r, e
}
func (s *stagedOwnershipRPC2087) HeaderByNumber(ctx context.Context, number *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(s, &header6565, &err6565)
	s.headers++
	h, e := s.fakeChainForWatcher.HeaderByNumber(ctx, number)
	if s.onCall != nil {
		s.onCall("header", s.headers)
	}
	return h, e
}
func (s *stagedOwnershipRPC2087) BlockNumber(ctx context.Context) (uint64, error) {
	s.heads++
	n, e := s.fakeChainForWatcher.BlockNumber(ctx)
	if s.onCall != nil {
		s.onCall("head", s.heads)
	}
	return n, e
}
func TestWatcher2087RevocationDuringCanonicalInspection(t *testing.T) {
	cases := []struct {
		name, at                        string
		count, receipts, headers, heads int
	}{
		{"first canonical header", "header", 1, 1, 1, 1},
		{"second receipt", "receipt", 2, 2, 1, 1},
		{"second canonical header", "header", 2, 2, 2, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hash := common.HexToHash("0x01")
			base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: successReceipt(20, 21000)}}
			rpc := &stagedOwnershipRPC2087{fakeChainForWatcher: base}
			revoked := false
			rpc.onCall = func(kind string, n int) {
				if kind == tc.at && n == tc.count {
					revoked = true
				}
			}
			sentinel := errors.New("lease revoked")
			w := NewWatcher(&fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "claim", TxHash: hash}}}, rpc, WatcherConfig{BatchSize: 1}, nil).WithSafetyGuard612(func(context.Context) error {
				if revoked {
					return sentinel
				}
				return nil
			})
			err := w.watchReceipts(context.Background())
			if !errors.Is(err, sentinel) {
				t.Fatalf("want revoked lease, got %v", err)
			}
			if rpc.receipts != tc.receipts || rpc.headers != tc.headers || rpc.heads != tc.heads {
				t.Fatalf("unexpected RPC calls: receipt=%d header=%d head=%d", rpc.receipts, rpc.headers, rpc.heads)
			}
		})
	}
}
