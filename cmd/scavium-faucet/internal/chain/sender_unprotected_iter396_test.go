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

type unprotectedSigner396 struct{ keyHex string }

func (s *unprotectedSigner396) Address() common.Address {
	key, err := crypto.HexToECDSA(s.keyHex)
	if err != nil {
		panic(err)
	}
	return crypto.PubkeyToAddress(key.PublicKey)
}
func (s *unprotectedSigner396) Sign(tx *types.Transaction, _ int64) (*types.Transaction, error) {
	key, err := crypto.HexToECDSA(s.keyHex)
	if err != nil {
		return nil, err
	}
	return types.SignTx(tx, types.HomesteadSigner{}, key)
}
func TestEthSenderRejectsUnprotectedLegacySignature396(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signer := &unprotectedSigner396{keyHex: common.Bytes2Hex(crypto.FromECDSA(key))}
	client := &fakeClient{chainID: 31337}
	sender := NewEthSender(client, signer, 31337, GasPolicy{MinGasPrice: big.NewInt(1)})
	_, err = sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "unprotected signature") {
		t.Fatalf("expected unprotected signature rejection: %v", err)
	}
	if client.sendCalled != 0 {
		t.Fatalf("broadcasted unsafe transaction %d times", client.sendCalled)
	}
}
