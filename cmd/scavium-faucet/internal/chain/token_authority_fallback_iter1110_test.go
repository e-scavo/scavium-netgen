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

type ownerWrappedError1110 struct {
	*roleAuthorityMock
	cause     error
	roleCalls int
}

func (m *ownerWrappedError1110) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) == 4 && string(msg.Data) == string(crypto.Keccak256([]byte("owner()"))[:4]) {
		return nil, m.cause
	}
	if len(msg.Data) >= 4 && string(msg.Data[:4]) == string(crypto.Keccak256([]byte("hasRole(bytes32,address)"))[:4]) {
		m.roleCalls++
	}
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1110PreservesOwnerRPCErrorIdentity(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	cause := errors.New("transport reset")
	m := &ownerWrappedError1110{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, cause: cause}
	_, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, common.HexToHash("0x01"))
	if !errors.Is(err, errAuthorityOwnerRPC) || !errors.Is(err, cause) || m.roleCalls != 0 {
		t.Fatalf("error identity or fallback: err=%v role=%d", err, m.roleCalls)
	}
}
