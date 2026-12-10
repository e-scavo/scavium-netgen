package main

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Historical deterministic Ethereum fixtures publish their computed identity
// explicitly. This adapter exists only in tests; production has no such fallback.
func (r recoveryRPC6417) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	h, err := r.HeaderByNumber(ctx, n)
	if err != nil || h == nil {
		return chain.CanonicalRPCBlock6488_18{}, err
	}
	return chain.CanonicalRPCBlock6488_18{Hash: h.Hash(), Header: h}, nil
}

// Keep the old reorg fixture's changed header visible to the stricter reader.
func (r *movingDetachedRPC6455) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	h, err := r.recoveryRPC6417.HeaderByNumber(ctx, n)
	if n.Sign() != 0 && r.headerReads >= 2 && r.changedHeader != nil {
		h = r.changedHeader
	}
	if err != nil || h == nil {
		return chain.CanonicalRPCBlock6488_18{}, err
	}
	return chain.CanonicalRPCBlock6488_18{Hash: h.Hash(), Header: h}, nil
}

type publishedRecoveryRPC6565 struct {
	recoveryRPC6417
	genesisHash common.Hash
	blockHash   common.Hash
	err         error
	reads       int
	reorg       bool
	wrongHeight bool
}

func (r *publishedRecoveryRPC6565) CanonicalRPCBlockByNumber6488_18(ctx context.Context, n *big.Int) (chain.CanonicalRPCBlock6488_18, error) {
	if r.err != nil {
		return chain.CanonicalRPCBlock6488_18{}, r.err
	}
	h, err := r.recoveryRPC6417.HeaderByNumber(ctx, n)
	hash := r.genesisHash
	if n.Sign() != 0 {
		r.reads++
		hash = r.blockHash
		if r.reorg && r.reads > 1 {
			hash = common.HexToHash("0x65650003")
		}
	}
	if r.wrongHeight {
		h = types.CopyHeader(h)
		h.Number = new(big.Int).Add(n, big.NewInt(1))
	}
	return chain.CanonicalRPCBlock6488_18{Hash: hash, Header: h}, err
}

func TestPublishedCanonical6565DetachedInspection(t *testing.T) {
	ctx := context.Background()
	path, header, receipt := detachedFixture6445(t)
	base, err := inspect6410(ctx, path, 31337)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatal(err)
	}
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("synthetic QBFT genesis")}
	published := common.HexToHash("0x65650001")
	receipt.BlockHash = published
	if published == header.Hash() {
		t.Fatal("fixture must exercise a distinct published identity")
	}
	makeRPC := func() *publishedRecoveryRPC6565 {
		return &publishedRecoveryRPC6565{
			recoveryRPC6417: recoveryRPC6417{chainID: 31337, head: 25, header: header, receipt: receipt, genesis: genesis},
			genesisHash:     common.HexToHash("0x65650002"), blockHash: published,
		}
	}
	for _, tc := range []struct {
		name string
		edit func(*publishedRecoveryRPC6565)
		want bool
	}{
		{"published QBFT identity", func(*publishedRecoveryRPC6565) {}, true},
		{"wrong canonical hash", func(r *publishedRecoveryRPC6565) { r.blockHash = common.HexToHash("0xdead") }, false},
		{"missing canonical hash", func(r *publishedRecoveryRPC6565) { r.blockHash = common.Hash{} }, false},
		{"same height reorg", func(r *publishedRecoveryRPC6565) { r.reorg = true }, false},
		{"canonical RPC unavailable", func(r *publishedRecoveryRPC6565) { r.err = errors.New("synthetic outage") }, false},
		{"contradictory height", func(r *publishedRecoveryRPC6565) { r.wrongHeight = true }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc := makeRPC()
			tc.edit(rpc)
			got, err := observeDetachedJournalRPC6444(ctx, path, base, rpc, 12)
			if !errors.Is(err, ErrManualReview6410) || got.RPC == nil || got.RPC.Canonical != tc.want {
				t.Fatalf("canonical=%+v err=%v want=%t", got.RPC, err, tc.want)
			}
			decision := classifyOperatorDecision6429(got)
			if decision.PayoutAuthorized || decision.FenceReleaseAuthorized {
				t.Fatal("read-only evidence authorized a mutation")
			}
		})
	}
	// A wrapper that hides the capability cannot restore the old generic fallback.
	stripped := struct{ recoveryRPCReader6417 }{makeRPC()}
	got, err := observeDetachedJournalRPC6444(ctx, path, base, stripped, 12)
	if !errors.Is(err, ErrManualReview6410) || got.RPC == nil || got.RPC.Canonical || got.RPC.Status != "rpc_unverified" {
		t.Fatalf("missing capability: %+v %v", got.RPC, err)
	}
	for _, mismatchedGenesis := range []bool{false, true} {
		one, two := makeRPC(), makeRPC()
		if mismatchedGenesis {
			two.genesisHash = common.HexToHash("0x6565bad")
		}
		got, err := corroborateDetachedJournalRPC6445(ctx, path, base, one, two, 12)
		if !errors.Is(err, ErrManualReview6410) || got.RPC == nil || got.RPC.Corroborated == mismatchedGenesis {
			t.Fatalf("genesis mismatch=%t: %+v %v", mismatchedGenesis, got.RPC, err)
		}
	}
	if !detachedIdentityMatches6444(ctx, path, base) {
		t.Fatal("inspection changed durable journal")
	}
}

func TestPublishedCanonical6565PendingBarrierCorroboration(t *testing.T) {
	ctx := context.Background()
	path, hash := signedRecoveryFixture6417(t)
	base, err := inspect6410(ctx, path, 31337)
	if !errors.Is(err, ErrManualReview6410) {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10), Extra: []byte("synthetic QBFT inclusion")}
	genesis := &types.Header{Number: big.NewInt(0), Extra: []byte("synthetic QBFT genesis")}
	published := common.HexToHash("0x65650011")
	rpc := publishedRecoveryRPC6565{
		recoveryRPC6417: recoveryRPC6417{chainID: 31337, head: 25, header: header, genesis: genesis,
			receipt: &types.Receipt{TxHash: hash, BlockHash: published, BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}},
		genesisHash: common.HexToHash("0x65650012"), blockHash: published,
	}
	other := rpc
	got, err := corroborateRecoveryRPC6419(ctx, path, base, &rpc, &other, 12)
	if !errors.Is(err, ErrManualReview6410) || got.RPC == nil || !got.RPC.Corroborated {
		t.Fatalf("published identity not corroborated: %+v %v", got.RPC, err)
	}
	other.genesisHash = common.HexToHash("0x65650013")
	got, err = corroborateRecoveryRPC6419(ctx, path, base, &rpc, &other, 12)
	if !errors.Is(err, ErrManualReview6410) || got.RPC == nil || got.RPC.Corroborated || got.RPC.Status != "rpc_disagreement" {
		t.Fatalf("different published genesis accepted: %+v %v", got.RPC, err)
	}
}
