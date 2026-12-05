package chain

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// A production-compatible in-process JSON-RPC endpoint intentionally supplies
// a Besu-like published hash different from generic Header.Hash(). This
// simulates consensus-specific block hashing without a private testnet node.
type blockRPC6488_18 struct {
	header         *types.Header
	published      common.Hash
	omitHash       bool
	mismatchNumber bool
}

func (s *blockRPC6488_18) GetBlockByNumber(_ context.Context, _ string, _ bool) (json.RawMessage, error) {
	buf, err := json.Marshal(s.header)
	if err != nil {
		return nil, err
	}
	obj := map[string]json.RawMessage{}
	if err := json.Unmarshal(buf, &obj); err != nil {
		return nil, err
	}
	delete(obj, "hash")
	if !s.omitHash {
		h, _ := json.Marshal(s.published.Hex())
		obj["hash"] = h
	}
	if s.mismatchNumber {
		obj["number"] = json.RawMessage(`"0x99"`)
	}
	return json.Marshal(obj)
}

func Test648818PublishedBlockHashFromRealEthclient(t *testing.T) {
	base := &types.Header{Number: big.NewInt(8980223), Difficulty: big.NewInt(1), Extra: []byte("BFT validators and seals"), GasLimit: 30000000}
	published := common.HexToHash("0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f")
	if base.Hash() == published {
		t.Fatal("fixture did not reproduce distinct published hash")
	}
	backend := &blockRPC6488_18{header: base, published: published}
	server := rpc.NewServer()
	if err := server.RegisterName("eth", backend); err != nil {
		t.Fatal(err)
	}
	connection := rpc.DialInProc(server)
	defer connection.Close()
	client := &Client{ec: ethclient.NewClient(connection)}
	got, err := client.HeaderByNumber(context.Background(), base.Number)
	if err != nil {
		t.Fatal(err)
	}
	if got.Hash() == published {
		t.Fatal("generic header unexpectedly already matches Besu-like RPC")
	}
	match, err := MatchCanonicalHeader6488_18(context.Background(), client, got, base.Number, published)
	if err != nil || !match {
		t.Fatalf("published hash rejected: match=%t err=%v", match, err)
	}
	match, err = MatchCanonicalHeader6488_18(context.Background(), client, got, base.Number, common.HexToHash("0x1234"))
	if err != nil || match {
		t.Fatalf("contradictory receipt was accepted: match=%t err=%v", match, err)
	}
	backend.omitHash = true
	if match, err = MatchCanonicalHeader6488_18(context.Background(), client, got, base.Number, published); match || err == nil {
		t.Fatalf("missing published hash accepted: match=%t err=%v", match, err)
	}
	backend.omitHash = false
	backend.mismatchNumber = true
	if match, err = MatchCanonicalHeader6488_18(context.Background(), client, got, base.Number, published); match || err == nil {
		t.Fatalf("contradictory height accepted: match=%t err=%v", match, err)
	}
	backend.mismatchNumber = false
	backend.header = types.CopyHeader(base)
	backend.header.ParentHash = common.HexToHash("0xbeef")
	if match, err = MatchCanonicalHeader6488_18(context.Background(), client, got, base.Number, published); match || err == nil {
		t.Fatalf("mixed parent/header accepted: match=%t err=%v", match, err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := MatchCanonicalHeader6488_18(canceled, client, got, base.Number, published); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled proof yielded %v", err)
	}
}

type publishedWatcher6488_18 struct {
	*fakeChainForWatcher
	hash       common.Hash
	secondHash common.Hash
	calls      int
}

func (c *publishedWatcher6488_18) CanonicalRPCBlockByNumber6488_18(_ context.Context, n *big.Int) (CanonicalRPCBlock6488_18, error) {
	c.calls++
	hash := c.hash
	if c.calls >= 2 && c.secondHash != (common.Hash{}) {
		hash = c.secondHash
	}
	return CanonicalRPCBlock6488_18{Hash: hash, Header: &types.Header{Number: new(big.Int).Set(n)}}, nil
}
func Test648818WatcherAcceptsPublishedBesuHashNotGenericHeaderHash(t *testing.T) {
	tx := common.HexToHash("0xab18")
	published := common.HexToHash("0xc55c135a81a783b481684bacbf79f7cbd8cf07258fcd6bc46706f2bf1dbcd95f")
	for _, tc := range []struct {
		name        string
		final       common.Hash
		wantConfirm bool
	}{
		{"stable-published-block", common.Hash{}, true},
		{"reorg-during-final-check", common.HexToHash("0x4711"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			receipt := &types.Receipt{TxHash: tx, BlockNumber: big.NewInt(100), BlockHash: published, Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			c := &publishedWatcher6488_18{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 120, receipts: map[common.Hash]*types.Receipt{tx: receipt}}, hash: published, secondHash: tc.final}
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "besu-6488.18", TxHash: tx}}}
			w := NewWatcher(store, c, WatcherConfig{PollInterval: time.Minute, MinConfirmations: 1, BatchSize: 10}, nil)
			if err := w.watchReceipts(context.Background()); err != nil {
				t.Fatal(err)
			}
			if (len(store.confirmed) == 1) != tc.wantConfirm {
				t.Fatalf("confirmed=%d want=%t", len(store.confirmed), tc.wantConfirm)
			}
			if c.calls < 2 {
				t.Fatalf("missing second published hash read, calls=%d", c.calls)
			}
		})
	}
}
