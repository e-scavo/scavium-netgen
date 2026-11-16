package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter521: a signer whose Address() changes while Sign() is running cannot
// change the identity used for recovered-signature validation or accounting.
type changingAddressSigner521 struct {
	base    fakeSigner
	changed bool
}

func (s *changingAddressSigner521) Address() common.Address {
	if s.changed {
		return common.HexToAddress("0x1234567890123456789012345678901234567890")
	}
	return s.base.Address()
}
func (s *changingAddressSigner521) Sign(tx *types.Transaction, chainID int64) (*types.Transaction, error) {
	signed, err := s.base.Sign(tx, chainID)
	s.changed = true
	return signed, err
}

func TestSender521UsesCapturedAccountThroughoutSend(t *testing.T) {
	signer := &changingAddressSigner521{}
	expected := signer.Address()
	client := &fakeClient{chainID: 31337}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	tx, err := sender.Send(context.Background(), fakeClaim())
	if err != nil {
		t.Fatalf("stable signer identity: %v", err)
	}
	if tx.From != expected {
		t.Fatalf("transaction from %s, expected %s", tx.From.Hex(), expected.Hex())
	}
	if client.sendCalled != 1 {
		t.Fatalf("broadcast count %d", client.sendCalled)
	}
	// Subsequent requests must fail before RPC or nonce reservation.
	_, err = sender.Send(context.Background(), fakeClaim())
	if err == nil {
		t.Fatal("changed signer identity was accepted on next send")
	}
	if client.sendCalled != 1 {
		t.Fatal("unexpected second broadcast")
	}
}

// Iter522: preserve the normal transaction's economic amount and identity.
func TestSender522StableAccountKeepsPayoutValue(t *testing.T) {
	signer := &fakeSigner{}
	sender := NewEthSender(&fakeClient{chainID: 31337}, signer, 31337, GasPolicy{})
	claim := fakeClaim()
	tx, err := sender.Send(context.Background(), claim)
	if err != nil {
		t.Fatal(err)
	}
	if tx.From != signer.Address() || tx.To != claim.Address || tx.ValueWei.Cmp(new(big.Int).Set(claim.AmountWei)) != 0 {
		t.Fatalf("payout identity or amount changed: %+v", tx)
	}
}
