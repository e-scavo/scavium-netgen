package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type wrongIdentitySigner struct {
	expected      common.Address
	privateKeyHex string
}

func (s *wrongIdentitySigner) Address() common.Address { return s.expected }
func (s *wrongIdentitySigner) Sign(tx *types.Transaction, chainID int64) (*types.Transaction, error) {
	key, err := crypto.HexToECDSA(s.privateKeyHex)
	if err != nil {
		return nil, err
	}
	return types.SignTx(tx, types.NewEIP155Signer(big.NewInt(chainID)), key)
}

func TestEthSenderRejectsProtectedSignatureFromDifferentAccount(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	other, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signer := &wrongIdentitySigner{expected: crypto.PubkeyToAddress(other.PublicKey), privateKeyHex: common.Bytes2Hex(crypto.FromECDSA(key))}
	client := &fakeClient{chainID: 31337}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	_, err = sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "signature does not match faucet address") {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.sendCalled != 0 {
		t.Fatalf("unexpected broadcast count %d", client.sendCalled)
	}
}
func TestEthSenderAcceptsProtectedSignatureFromConfiguredAccount(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signer := &wrongIdentitySigner{expected: crypto.PubkeyToAddress(key.PublicKey), privateKeyHex: common.Bytes2Hex(crypto.FromECDSA(key))}
	client := &fakeClient{chainID: 31337}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	_, err = sender.Send(context.Background(), fakeClaim())
	if err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if client.sendCalled != 1 {
		t.Fatalf("broadcast count %d", client.sendCalled)
	}
}
