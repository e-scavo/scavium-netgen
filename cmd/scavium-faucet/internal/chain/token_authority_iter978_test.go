package chain

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type cancelRole978 struct {
	roleAuthorityMock
	cancel    context.CancelFunc
	roleCalls int
}

func (m *cancelRole978) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	out, err := m.roleAuthorityMock.CallContract(ctx, msg, at)
	if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("hasRole(bytes32,address)"))[:4]) {
		m.roleCalls++
		m.cancel()
	}
	return out, err
}
func TestAuthority978RoleCancellationCannotAuthorize(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancelRole978{roleAuthorityMock: roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, cancel: cancel}
	ev, err := VerifyERC20Role(ctx, rpc, 31337, contract, signer, 12, role)
	if !errors.Is(err, context.Canceled) || ev.Mechanism != "" || rpc.roleCalls != 1 {
		t.Fatalf("ev=%+v err=%v roleCalls=%d", ev, err, rpc.roleCalls)
	}
}
