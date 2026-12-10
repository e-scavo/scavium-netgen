package app

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type startupPublished6565 struct {
	chain.ChainClient
	header *types.Header
	hash   common.Hash
}

func (r *startupPublished6565) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return types.CopyHeader(r.header), nil
}

func (r *startupPublished6565) CanonicalRPCBlockByNumber6488_18(context.Context, *big.Int) (canonicalrpc.Block, error) {
	return canonicalrpc.Block{Hash: r.hash, Header: types.CopyHeader(r.header)}, nil
}

type startupNoPublished6565 struct{ chain.ChainClient }

func (startupNoPublished6565) HeaderByNumber(_ context.Context, n *big.Int) (*types.Header, error) {
	return &types.Header{Number: new(big.Int).Set(n)}, nil
}

func Test6565StartupBroadcastForwardsPublishedIdentity(t *testing.T) {
	header := &types.Header{Number: big.NewInt(42), Difficulty: big.NewInt(0), Extra: []byte("synthetic QBFT header")}
	rpc := &startupPublished6565{header: header, hash: common.HexToHash("0x6565")}
	if header.Hash() == rpc.hash {
		t.Fatal("fixture generic hash should differ")
	}
	reader := strictStartupBroadcastReader2770{ChainClient: rpc, CanonicalHeaderClient: rpc}
	if ok, err := chain.MatchCanonicalHeader6488_18(context.Background(), reader, header, header.Number, rpc.hash); !ok || err != nil {
		t.Fatalf("published capability hidden: %v %v", ok, err)
	}
	bare := startupNoPublished6565{}
	reader = strictStartupBroadcastReader2770{ChainClient: bare, CanonicalHeaderClient: bare}
	if _, err := reader.CanonicalRPCBlockByNumber6488_18(context.Background(), header.Number); !errors.Is(err, canonicalrpc.ErrUnavailable) {
		t.Fatalf("missing capability accepted: %v", err)
	}
}
