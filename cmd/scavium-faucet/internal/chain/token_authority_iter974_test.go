package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"testing"
)

type cancelInterface974 struct {
	authorityMock
	cancel         context.CancelFunc
	interfaceCalls int
}

func (m *cancelInterface974) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	result, err := m.authorityMock.CallContract(ctx, msg, at)
	// ERC165 selector: 0x01ffc9a7
	if len(msg.Data) == 36 && msg.Data[0] == 0x01 && msg.Data[1] == 0xff && msg.Data[2] == 0xc9 && msg.Data[3] == 0xa7 {
		m.interfaceCalls++
		if m.interfaceCalls == 1 {
			m.cancel()
		}
	}
	return result, err
}
func TestAuthority974StopsAfterFirstERC165Cancellation(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancelInterface974{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: common.HexToAddress("0x3333333333333333333333333333333333333333")}, cancel: cancel}
	ev, err := VerifyERC20Role(ctx, rpc, 31337, contract, signer, 12, common.HexToHash("0x01"))
	if !errors.Is(err, context.Canceled) || ev.Mechanism != "" || rpc.interfaceCalls != 1 {
		t.Fatalf("cancel must stop role RPC: calls=%d evidence=%+v err=%v", rpc.interfaceCalls, ev, err)
	}
}
