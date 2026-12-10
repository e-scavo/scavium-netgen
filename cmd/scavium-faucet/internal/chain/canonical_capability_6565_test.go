package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type headerWithoutPublished6565 struct{ ChainClient }

func (*headerWithoutPublished6565) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	return &types.Header{Number: new(big.Int).Set(n)}, nil
}

func Test6565CanonicalCapabilityMissingFailsClosed(t *testing.T) {
	reader := &headerWithoutPublished6565{}
	header, err := reader.HeaderByNumber(context.Background(), big.NewInt(100))
	if err != nil {
		t.Fatal(err)
	}
	// Even an exactly matching generic Ethereum hash cannot substitute for a
	// missing published identity capability on a production adapter.
	if ok, err := MatchCanonicalHeader6488_18(context.Background(), reader, header, header.Number, header.Hash()); ok || !errors.Is(err, canonicalrpc.ErrUnavailable) {
		t.Fatalf("unsafe fallback: %v %v", ok, err)
	}
	if hash, err := PublishedCanonicalHeaderHash6488_18(context.Background(), reader, header); hash != (common.Hash{}) || !errors.Is(err, canonicalrpc.ErrUnavailable) {
		t.Fatalf("unsafe hash: %v %v", hash, err)
	}
	watcher := &WatcherReadFallback6388{primary: reader, primaryHeaders: reader}
	if block, err := watcher.CanonicalRPCBlockByNumber6488_18(context.Background(), header.Number); block.Hash != (common.Hash{}) || !errors.Is(err, canonicalrpc.ErrUnavailable) {
		t.Fatalf("watcher generic fallback: %v %v", block, err)
	}
}
