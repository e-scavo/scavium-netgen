package chain

import (
	"context"
	"errors"
	"io"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type readNode6388 struct {
	ChainClient
	id          int64
	headers     map[uint64]*types.Header
	receipt     *types.Receipt
	readErr     error
	semanticErr error
	number      uint64
	closed      bool
	sends       int
	reads       int
}

func (n *readNode6388) ChainID(context.Context) (*big.Int, error) { return big.NewInt(n.id), nil }
func (n *readNode6388) HeaderByNumber(_ context.Context, b *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(n, &header6565, &err6565)
	if n.readErr != nil {
		return nil, n.readErr
	}
	height := n.number
	if b != nil {
		height = b.Uint64()
	}
	return n.headers[height], nil
}
func (n *readNode6388) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	n.reads++
	if n.semanticErr != nil {
		return nil, n.semanticErr
	}
	if n.readErr != nil {
		return nil, n.readErr
	}
	return n.receipt, nil
}
func (n *readNode6388) BlockNumber(context.Context) (uint64, error) {
	if n.readErr != nil {
		return 0, n.readErr
	}
	return n.number, nil
}
func (n *readNode6388) SendTransaction(context.Context, *types.Transaction) error {
	n.sends++
	return nil
}
func (n *readNode6388) Close() { n.closed = true }
func readHead6388(n uint64, marker string) *types.Header {
	return &types.Header{Number: new(big.Int).SetUint64(n), Extra: []byte(marker)}
}
func readNodes6388() (*readNode6388, *readNode6388) {
	gen := readHead6388(0, "genesis")
	anchor := readHead6388(88, "trusted")
	a := &readNode6388{id: 31337, number: 100, headers: map[uint64]*types.Header{0: gen, 88: anchor}, receipt: &types.Receipt{Status: 1}}
	b := &readNode6388{id: 31337, number: 105, headers: map[uint64]*types.Header{0: gen, 88: anchor}, receipt: &types.Receipt{Status: 1}}
	return a, b
}
func TestReadFallback6388TransportAndNoBroadcast(t *testing.T) {
	a, b := readNodes6388()
	calls := 0
	client, err := newWatcherReadFallback6388(context.Background(), a, []string{"standby"}, 31337, 12, func(context.Context, string) (ClosableChainClient, error) { calls++; return b, nil })
	if err != nil {
		t.Fatal(err)
	}
	a.readErr = io.EOF
	got, err := client.TransactionReceipt(context.Background(), common.Hash{})
	if err != nil || got == nil || calls != 1 || !b.closed {
		t.Fatalf("receipt=%v err=%v calls=%d closed=%v", got, err, calls, b.closed)
	}
	if err = client.SendTransaction(context.Background(), nil); err == nil || a.sends != 0 || b.sends != 0 {
		t.Fatalf("broadcast allowed: err=%v sends=%d/%d", err, a.sends, b.sends)
	}
}
func TestReadFallback6389RejectsDivergentAndNonTransport(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*readNode6388)
	}{
		{"wrong-chain", func(b *readNode6388) { b.id = 22 }},
		{"wrong-genesis", func(b *readNode6388) { b.headers[0] = readHead6388(0, "different") }},
		{"fork-anchor", func(b *readNode6388) { b.headers[88] = readHead6388(88, "fork") }},
		{"behind-anchor", func(b *readNode6388) { b.headers[88] = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := readNodes6388()
			c, err := newWatcherReadFallback6388(context.Background(), a, []string{"standby"}, 31337, 12, func(context.Context, string) (ClosableChainClient, error) { return b, nil })
			if err != nil {
				t.Fatal(err)
			}
			a.readErr = io.EOF
			tc.mutate(b)
			_, err = c.TransactionReceipt(context.Background(), common.Hash{})
			if err == nil || b.reads != 0 || !b.closed {
				t.Fatalf("unexpected result %v reads=%d closed=%v", err, b.reads, b.closed)
			}
		})
	}
	a, b := readNodes6388()
	calls := 0
	c, err := newWatcherReadFallback6388(context.Background(), a, []string{"standby"}, 31337, 12, func(context.Context, string) (ClosableChainClient, error) { calls++; return b, nil })
	if err != nil {
		t.Fatal(err)
	}
	a.semanticErr = ethereum.NotFound
	_, err = c.TransactionReceipt(context.Background(), common.Hash{})
	if !errors.Is(err, ethereum.NotFound) || calls != 0 {
		t.Fatalf("semantic error retried: %v calls=%d", err, calls)
	}
}
func TestReadFallback6390CanceledAndExhausted(t *testing.T) {
	a, _ := readNodes6388()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := newWatcherReadFallback6388(ctx, a, []string{"backup"}, 31337, 12, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled %v", err)
	}
	calls := 0
	c, err := newWatcherReadFallback6388(context.Background(), a, []string{"dead-1", "dead-2"}, 31337, 12, func(context.Context, string) (ClosableChainClient, error) { calls++; return nil, io.EOF })
	if err != nil {
		t.Fatal(err)
	}
	a.readErr = io.EOF
	_, err = c.TransactionReceipt(context.Background(), common.Hash{})
	if err == nil || calls != 2 || !strings.Contains(err.Error(), "fallback") {
		t.Fatalf("failure=%v attempts=%d", err, calls)
	}
}
