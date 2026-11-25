package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"testing"
)

type errorCancel2490 struct {
	*pendingNonceFixture504
	cancel context.CancelFunc
	at     string
}

func (c *errorCancel2490) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	if c.at == "gas" {
		c.cancel()
		return nil, errors.New("transport gas failure")
	}
	return c.pendingNonceFixture504.SuggestGasPrice(ctx)
}
func (c *errorCancel2490) BalanceAt(ctx context.Context, a common.Address, b *big.Int) (*big.Int, error) {
	if c.at == "balance" {
		c.cancel()
		return nil, errors.New("transport balance failure")
	}
	return c.pendingNonceFixture504.BalanceAt(ctx, a, b)
}
func (c *errorCancel2490) PendingNonceAt(ctx context.Context, a common.Address) (uint64, error) {
	if c.at == "nonce" {
		c.cancel()
		return 0, errors.New("transport nonce failure")
	}
	return c.pendingNonceFixture504.PendingNonceAt(ctx, a)
}
func TestSender2490RPCErrorCancellationPrecedence(t *testing.T) {
	for _, at := range []string{"gas", "balance", "nonce"} {
		t.Run(at, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			client := &errorCancel2490{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2490}, cancel: cancel, at: at}
			journal := &journalFailureFixture526{}
			sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
			sender.SetJournal(journal)
			sender.RequireDurableLiveSafety()
			_, err := sender.Send(ctx, fakeClaim())
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("%s: expected context cancellation, got %v", at, err)
			}
			if journal.calls != 0 || client.sendCalled != 0 {
				t.Fatalf("%s: cancelled RPC crossed journal/broadcast boundary", at)
			}
			client.at = ""
			if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
				t.Fatalf("%s: healthy successor: %v", at, err)
			}
			if journal.calls != 1 || client.sendCalled != 1 {
				t.Fatalf("%s: healthy successor not exactly once", at)
			}
		})
	}
}
