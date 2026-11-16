package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

type policyMutatingClient538 struct {
	*fakeClient
	floor  *big.Int
	signed *types.Transaction
}

func (c *policyMutatingClient538) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	c.floor.SetInt64(1000)
	return c.fakeClient.SuggestGasPrice(ctx)
}
func (c *policyMutatingClient538) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	c.signed = tx
	return c.fakeClient.SendTransaction(ctx, tx)
}
func TestSender538GasPolicySnapshotBeforeRPC(t *testing.T) {
	floor := big.NewInt(2)
	client := &policyMutatingClient538{fakeClient: &fakeClient{chainID: 31337, gasPrice: big.NewInt(1)}, floor: floor}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{MinGasPrice: floor})
	if _, err := sender.Send(context.Background(), fakeClaim()); err != nil {
		t.Fatal(err)
	}
	if client.signed == nil || client.signed.GasPrice().Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("gas price changed by RPC mutation: %v", client.signed)
	}
}
func TestDryRun539CopiesAmount(t *testing.T) {
	claim := fakeClaim()
	original := new(big.Int).Set(claim.AmountWei)
	tx, err := NewDryRunSender(claim.Address).Send(context.Background(), claim)
	if err != nil {
		t.Fatal(err)
	}
	claim.AmountWei.SetInt64(1)
	if tx.ValueWei == claim.AmountWei || tx.ValueWei.Cmp(original) != 0 {
		t.Fatal("dry-run transaction aliases claim amount")
	}
}
func TestDryRun540RejectsCancelledAndInvalidInputs(t *testing.T) {
	sender := NewDryRunSender(fakeClaim().Address)
	claim := fakeClaim()
	if _, err := sender.Send(nil, claim); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := sender.Send(ctx, claim); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
	claim.AmountWei = nil
	if _, err := sender.Send(context.Background(), claim); err == nil {
		t.Fatal("nil amount accepted")
	}
	claim.AmountWei = big.NewInt(-1)
	if _, err := sender.Send(context.Background(), claim); err == nil {
		t.Fatal("negative amount accepted")
	}
	var nilSender *DryRunSender
	if _, err := nilSender.Send(context.Background(), fakeClaim()); err == nil {
		t.Fatal("nil sender accepted")
	}
}
