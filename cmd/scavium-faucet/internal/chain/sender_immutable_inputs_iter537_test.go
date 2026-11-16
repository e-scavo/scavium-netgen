package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The chain RPC can mutate the original caller-owned amount during preflight.
// The signed payment must retain the amount captured before the RPC call.
type mutateAmountClient535 struct {
	*fakeClient
	amount *big.Int
	sent   *types.Transaction
}

func (c *mutateAmountClient535) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	c.amount.SetInt64(999)
	return c.fakeClient.SuggestGasPrice(ctx)
}
func (c *mutateAmountClient535) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	c.sent = tx
	return c.fakeClient.SendTransaction(ctx, tx)
}
func TestSender535AmountSnapshotAcrossRPC(t *testing.T) {
	claim := fakeClaim()
	original := new(big.Int).Set(claim.AmountWei)
	client := &mutateAmountClient535{fakeClient: &fakeClient{chainID: 31337}, amount: claim.AmountWei}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	result, err := sender.Send(context.Background(), claim)
	if err != nil {
		t.Fatal(err)
	}
	if client.sent == nil || client.sent.Value().Cmp(original) != 0 || result.ValueWei.Cmp(original) != 0 {
		t.Fatal("caller mutation changed signed payout")
	}
	claim.AmountWei.SetInt64(1)
	if result.ValueWei.Cmp(original) != 0 {
		t.Fatal("returned amount aliases caller")
	}
}

// A gas-price response may be backed by shared mutable state. The sender must
// not alter the node's object when applying a policy floor.
func TestSender536GasPriceFloorDoesNotMutateRPCValue(t *testing.T) {
	price := big.NewInt(1)
	client := &fakeClient{chainID: 31337, gasPrice: price}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{MinGasPrice: big.NewInt(2)})
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatal(err)
	}
	if price.Int64() != 1 {
		t.Fatalf("shared RPC gas price mutated: %v", price)
	}
}

type nilJournal537 struct{}

func (*nilJournal537) PrepareSignedTransaction(context.Context, string, common.Hash, []byte, uint64, common.Address, int64) error {
	panic("typed nil journal invoked")
}
func TestSender537TypedNilJournalFailsClosedInLiveMode(t *testing.T) {
	client := &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 5}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	var j *nilJournal537
	sender.SetJournal(j)
	sender.RequireDurableLiveSafety()
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "journal") {
		t.Fatalf("typed nil live journal: %v", err)
	}
	if client.sendCalled != 0 || client.pendingCalls != 0 {
		t.Fatal("invalid live journal reached RPC")
	}
}
func TestSender537TypedNilJournalNonLiveDoesNotPanic(t *testing.T) {
	sender := NewEthSender(&fakeClient{chainID: 31337}, &fakeSigner{}, 31337, GasPolicy{})
	var j *nilJournal537
	sender.SetJournal(j)
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil || tx.Status != domain.ClaimStatusSent {
		t.Fatalf("non-live typed nil journal: %v", err)
	}
}
