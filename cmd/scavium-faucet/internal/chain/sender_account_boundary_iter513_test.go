package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestSender511RejectsChangedSignerAccountBeforeRPC(t *testing.T) {
	client := &fakeClient{chainID: 31337}
	signer := &fakeSigner{}
	sender := NewEthSender(client, signer, 31337, GasPolicy{})
	signer.addr = common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "differs from signer") {
		t.Fatalf("changed signer: %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("changed signer reached nonce or broadcast")
	}
}

func TestSender512RejectsImpossibleBalanceBeforeNonce(t *testing.T) {
	client := &fakeClient{chainID: 31337, balance: new(big.Int).Lsh(big.NewInt(1), 256)}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	_, err := sender.Send(context.Background(), fakeClaim())
	if err == nil || !strings.Contains(err.Error(), "uint256 faucet balance") {
		t.Fatalf("invalid balance: %v", err)
	}
	if client.nonceCalls != 0 || client.sendCalled != 0 {
		t.Fatal("invalid balance reached nonce or broadcast")
	}
}

func TestSender513StableSignerIdentityPreserved(t *testing.T) {
	signer := &fakeSigner{}
	sender := NewEthSender(&fakeClient{chainID: 31337}, signer, 31337, GasPolicy{})
	if sender.nonceMgr.address != signer.Address() {
		t.Fatal("nonce account not bound to signer")
	}
}
