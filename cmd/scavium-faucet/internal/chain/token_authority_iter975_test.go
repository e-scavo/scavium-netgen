package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

type cancelSupply975 struct {
	authorityMock
	cancel       context.CancelFunc
	supplyCalls  int
	balanceCalls int
}

func (m *cancelSupply975) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	output, err := m.authorityMock.CallContract(ctx, msg, at)
	if len(msg.Data) >= 4 {
		selector := crypto.Keccak256([]byte("totalSupply()"))[:4]
		if string(msg.Data[:4]) == string(selector) {
			m.supplyCalls++
			m.cancel()
		}
		selector = crypto.Keccak256([]byte("balanceOf(address)"))[:4]
		if string(msg.Data[:4]) == string(selector) {
			m.balanceCalls++
		}
	}
	return output, err
}
func TestAuthority975CancelSupplyDoesNotCallBalance(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancelSupply975{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, cancel: cancel}
	ev, err := VerifyERC20Owner(ctx, rpc, 31337, contract, signer, 12)
	if !errors.Is(err, context.Canceled) || ev.Mechanism != "" || rpc.supplyCalls != 1 || rpc.balanceCalls != 0 {
		t.Fatalf("must stop after supply: supply=%d balance=%d evidence=%+v err=%v", rpc.supplyCalls, rpc.balanceCalls, ev, err)
	}
}
