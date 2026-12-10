package canonicalrpc

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type caller6565 struct {
	raw    json.RawMessage
	err    error
	cancel context.CancelFunc
	calls  int
}

func (c *caller6565) CallContext(ctx context.Context, out interface{}, method string, args ...interface{}) error {
	c.calls++
	if method != "eth_getBlockByNumber" || len(args) != 2 || args[0] != "0x64" || args[1] != false {
		return errors.New("unexpected RPC shape")
	}
	if c.cancel != nil {
		c.cancel()
	}
	if c.err != nil {
		return c.err
	}
	*(out.(*json.RawMessage)) = append(json.RawMessage(nil), c.raw...)
	return nil
}

func rawBlock6565(t *testing.T, header *types.Header, hash common.Hash) map[string]json.RawMessage {
	t.Helper()
	data, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]json.RawMessage
	if err = json.Unmarshal(data, &object); err != nil {
		t.Fatal(err)
	}
	object["hash"], err = json.Marshal(hash)
	if err != nil {
		t.Fatal(err)
	}
	return object
}

func encodeBlock6565(t *testing.T, object map[string]json.RawMessage) json.RawMessage {
	t.Helper()
	data, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func Test6565PublishedCanonicalBlockReadAndRejectMalformed(t *testing.T) {
	header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(1), Extra: []byte("synthetic QBFT fields"), GasLimit: 30000000}
	published := common.HexToHash("0x6565")
	if header.Hash() == published {
		t.Fatal("fixture lacks different generic hash")
	}
	for _, tc := range []struct {
		name   string
		mutate func(map[string]json.RawMessage)
		raw    string
		fail   bool
	}{
		{name: "published hash differs from generic"},
		{name: "absent hash", mutate: func(o map[string]json.RawMessage) { delete(o, "hash") }, fail: true},
		{name: "null hash", mutate: func(o map[string]json.RawMessage) { o["hash"] = json.RawMessage("null") }, fail: true},
		{name: "zero hash", mutate: func(o map[string]json.RawMessage) {
			o["hash"] = json.RawMessage(`"0x0000000000000000000000000000000000000000000000000000000000000000"`)
		}, fail: true},
		{name: "malformed hash", mutate: func(o map[string]json.RawMessage) { o["hash"] = json.RawMessage(`"0x1234"`) }, fail: true},
		{name: "different height", mutate: func(o map[string]json.RawMessage) { o["number"] = json.RawMessage(`"0x65"`) }, fail: true},
		{name: "missing height", mutate: func(o map[string]json.RawMessage) { delete(o, "number") }, fail: true},
		{name: "missing required header field", mutate: func(o map[string]json.RawMessage) { delete(o, "parentHash") }, fail: true},
		{name: "null block", raw: "  null  ", fail: true},
		{name: "invalid JSON", raw: "{", fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			object := rawBlock6565(t, header, published)
			if tc.mutate != nil {
				tc.mutate(object)
			}
			raw := encodeBlock6565(t, object)
			if tc.raw != "" {
				raw = json.RawMessage(tc.raw)
			}
			caller := &caller6565{raw: raw}
			block, err := ReadBlock(context.Background(), caller, header.Number)
			if tc.fail {
				if !errors.Is(err, ErrMalformed) || block.Hash != (common.Hash{}) {
					t.Fatalf("accepted malformed response: %+v %v", block, err)
				}
				return
			}
			if err != nil || block.Hash != published || block.Header.Number.Cmp(header.Number) != 0 || caller.calls != 1 {
				t.Fatalf("block=%+v err=%v calls=%d", block, err, caller.calls)
			}
		})
	}
}

func Test6565PublishedCanonicalRPCFailuresAndCancellation(t *testing.T) {
	rpcErr := errors.New("injected RPC error")
	caller := &caller6565{err: rpcErr}
	if _, err := ReadBlock(context.Background(), caller, big.NewInt(100)); !errors.Is(err, rpcErr) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	caller = &caller6565{}
	if _, err := ReadBlock(ctx, caller, big.NewInt(100)); !errors.Is(err, context.Canceled) || caller.calls != 0 {
		t.Fatalf("err=%v calls=%d", err, caller.calls)
	}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	caller = &caller6565{cancel: cancel}
	if _, err := ReadBlock(ctx, caller, big.NewInt(100)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var nilCaller *caller6565
	if _, err := ReadBlock(context.Background(), nilCaller, big.NewInt(100)); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	for _, number := range []*big.Int{nil, big.NewInt(-1), new(big.Int).Lsh(big.NewInt(1), 65)} {
		if _, err := ReadBlock(context.Background(), &caller6565{}, number); err == nil {
			t.Fatal("malformed height accepted")
		}
	}
}

type reader6565 struct {
	block  Block
	err    error
	cancel context.CancelFunc
}

func (r *reader6565) CanonicalRPCBlockByNumber6488_18(context.Context, *big.Int) (Block, error) {
	if r.cancel != nil {
		r.cancel()
	}
	return r.block, r.err
}

func Test6565PublishedHeaderMatchReorgAndStrictCapability(t *testing.T) {
	header := &types.Header{Number: big.NewInt(100), Difficulty: big.NewInt(0), Extra: []byte("same response")}
	published := common.HexToHash("0x6565")
	reader := &reader6565{block: Block{Hash: published, Header: types.CopyHeader(header)}}
	if ok, err := MatchHeader(context.Background(), reader, header, header.Number, published); !ok || err != nil {
		t.Fatalf("canonical rejected %v %v", ok, err)
	}
	if ok, err := MatchHeader(context.Background(), reader, header, header.Number, header.Hash()); ok || err != nil {
		t.Fatalf("generic hash accepted %v %v", ok, err)
	}
	reader.block.Hash = common.HexToHash("0xbeef")
	if ok, err := MatchHeader(context.Background(), reader, header, header.Number, published); ok || err != nil {
		t.Fatalf("reorg accepted %v %v", ok, err)
	}
	reader.block.Header.Extra = []byte("mixed header")
	if _, err := PublishedHeaderHash(context.Background(), reader, header); !errors.Is(err, ErrHeaderMismatch) {
		t.Fatal(err)
	}
	reader.block.Header = types.CopyHeader(header)
	reader.block.Header.Number = big.NewInt(101)
	if _, err := PublishedHeaderHash(context.Background(), reader, header); !errors.Is(err, ErrHeaderMismatch) {
		t.Fatal(err)
	}
	var missing *reader6565
	if _, err := PublishedHeaderHash(context.Background(), missing, header); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	reader.block = Block{Header: types.CopyHeader(header)}
	if _, err := PublishedHeaderHash(context.Background(), reader, header); !errors.Is(err, ErrMalformed) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader.cancel = cancel
	if _, err := PublishedHeaderHash(ctx, reader, header); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
