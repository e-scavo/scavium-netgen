package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2483-2485: external RPC implementations may ignore context cancellation
// and return a successful value. The sender must not perform the next external
// operation, reserve a nonce, sign, persist a journal or broadcast afterward.
type cancelPreflight2483 struct {
	*pendingNonceFixture504
	cancel                 context.CancelFunc
	cancelAt               string
	gasCalls, balanceCalls int
}

func (c *cancelPreflight2483) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	c.gasCalls++
	value, err := c.pendingNonceFixture504.SuggestGasPrice(ctx)
	if c.cancelAt == "gas" {
		c.cancel()
	}
	return value, err
}
func (c *cancelPreflight2483) BalanceAt(ctx context.Context, address common.Address, block *big.Int) (*big.Int, error) {
	c.balanceCalls++
	value, err := c.pendingNonceFixture504.BalanceAt(ctx, address, block)
	if c.cancelAt == "balance" {
		c.cancel()
	}
	return value, err
}
func TestSender2483CancelledPreflightRPCStopsBeforeNextBoundary(t *testing.T) {
	for _, at := range []string{"gas", "balance"} {
		t.Run(at, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			client := &cancelPreflight2483{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 2483}, cancel: cancel, cancelAt: at}
			journal := &journalFailureFixture526{}
			sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
			sender.SetJournal(journal)
			sender.RequireDurableLiveSafety()
			_, err := sender.Send(ctx, fakeClaim())
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation, got %v", err)
			}
			wantBalance := 0
			if at == "balance" {
				wantBalance = 1
			}
			if client.balanceCalls != wantBalance || client.pendingCalls != 0 || journal.calls != 0 || client.sendCalled != 0 {
				t.Fatalf("cancelled %s crossed boundary: balance=%d pending=%d journal=%d broadcast=%d", at, client.balanceCalls, client.pendingCalls, journal.calls, client.sendCalled)
			}
			client.cancelAt = ""
			if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
				t.Fatalf("healthy successor failed: %v", err)
			}
			if client.pendingCalls != 1 || journal.calls != 1 || client.sendCalled != 1 {
				t.Fatalf("healthy successor did not complete exactly once")
			}
		})
	}
}
