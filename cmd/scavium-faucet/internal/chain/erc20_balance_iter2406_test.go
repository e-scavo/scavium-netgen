package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

type balanceCaller2406 struct {
	calls  int
	output []byte
	err    error
	after  func()
}

func (c *balanceCaller2406) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	c.calls++
	if msg.To == nil || len(msg.Data) != 36 || string(msg.Data[:4]) != string([]byte{0x70, 0xa0, 0x82, 0x31}) {
		return nil, errors.New("invalid calldata")
	}
	if c.after != nil {
		c.after()
	}
	return c.output, c.err
}
func TestERC20Balance2406RejectsNilAndCancelledWithoutCallingProvider(t *testing.T) {
	c := &balanceCaller2406{}
	if _, err := ERC20BalanceOf(nil, c, common.Address{}, common.Address{}); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ERC20BalanceOf(ctx, c, common.Address{}, common.Address{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
	var typedNil *balanceCaller2406
	if _, err := ERC20BalanceOf(context.Background(), typedNil, common.Address{}, common.Address{}); err == nil {
		t.Fatal("typed nil accepted")
	}
	if c.calls != 0 {
		t.Fatalf("provider called %d times", c.calls)
	}
}
func TestERC20Balance2406StrictABIAndCancellation(t *testing.T) {
	for _, n := range []int{0, 31, 33, 64} {
		c := &balanceCaller2406{output: make([]byte, n)}
		if _, err := ERC20BalanceOf(context.Background(), c, common.Address{}, common.Address{}); err == nil {
			t.Fatalf("accepted %d-byte ABI", n)
		}
	}
	good := make([]byte, 32)
	good[31] = 7
	c := &balanceCaller2406{output: good}
	got, err := ERC20BalanceOf(context.Background(), c, common.Address{}, common.Address{})
	if err != nil || got.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("valid balance=%v err=%v", got, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c = &balanceCaller2406{output: good, after: cancel}
	got, err = ERC20BalanceOf(ctx, c, common.Address{}, common.Address{})
	if got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled response balance=%v err=%v", got, err)
	}
}
