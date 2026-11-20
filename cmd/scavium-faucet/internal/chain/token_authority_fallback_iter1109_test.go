package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type ownerRPCFailure1109 struct {
	*roleAuthorityMock
	ownerCalls int
	roleCalls  int
}

func (m *ownerRPCFailure1109) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) == 4 && string(msg.Data) == string(crypto.Keccak256([]byte("owner()"))[:4]) {
		m.ownerCalls++
		return nil, errors.New("upstream unavailable")
	}
	if len(msg.Data) >= 4 && string(msg.Data[:4]) == string(crypto.Keccak256([]byte("hasRole(bytes32,address)"))[:4]) {
		m.roleCalls++
	}
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1109DoesNotFallbackAfterOwnerRPCFailure(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	m := &ownerRPCFailure1109{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}}
	ev, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
	if !errors.Is(err, errAuthorityOwnerRPC) || ev.Mechanism != "" || m.ownerCalls != 1 || m.roleCalls != 0 {
		t.Fatalf("unsafe fallback: ev=%+v err=%v owner=%d role=%d", ev, err, m.ownerCalls, m.roleCalls)
	}
}
func TestAuthority1109FallbackStillWorksForNonOwner(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	m := &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}
	ev, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
	if err != nil || ev.Mechanism != "access_control:"+role.Hex() {
		t.Fatalf("role fallback: ev=%+v err=%v", ev, err)
	}
}
